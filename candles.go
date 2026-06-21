package main

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// Candle: main chart uses o,h,l,c as *session cumulative* token in the bucket;
// v is *real-time consumption* (sum of snapshot deltas) in the bucket.
type Candle struct {
	T      int64   `json:"t"` // bucket start (Unix seconds, UTC)
	Open   float64 `json:"o"`
	High   float64 `json:"h"`
	Low    float64 `json:"l"`
	Close  float64 `json:"c"`
	Volume int64   `json:"v"` // period consumption (sum of deltas)
}

// CumPoint is session cumulative token at each snapshot (for smooth cumulative curve).
type CumPoint struct {
	T   int64   `json:"t"`
	Cum float64 `json:"cum"`
}

type AgentKline struct {
	AgentID     string     `json:"agent_id"`
	DisplayName string     `json:"display_name"`
	Candles     []Candle   `json:"candles"`
	CumLine     []CumPoint `json:"cum_line"`
	LastTotal   int64    `json:"last_total"`
	RatePerMin  float64  `json:"rate_per_min"` // avg consumption last up-to-3 buckets
}

type KlineResponse struct {
	IntervalSec int                    `json:"interval_sec"`
	Minutes     int                    `json:"minutes"`
	GeneratedAt time.Time              `json:"generated_at"`
	Agents      []AgentKline           `json:"agents"`
	Market      KlineMarketSnapshot    `json:"market"`
}

type KlineMarketSnapshot struct {
	ActiveRunning   int     `json:"active_running"`
	TopMoverID      string  `json:"top_mover_id"`
	TopMoverName    string  `json:"top_mover_name"`
	TopMoverRate    float64 `json:"top_mover_rate_per_min"`
	TotalRatePerMin float64 `json:"total_rate_per_min"`
	HotSharePct     float64 `json:"hot_share_pct"` // top mover / total rate
}

func (s *SnapshotStore) KlineAllCanonical(intervalSec, minutes int, names map[string]string, bl *SessionBaseline) (*KlineResponse, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("snapshot store unavailable")
	}
	if intervalSec < 5 {
		intervalSec = 60
	}
	if minutes <= 0 || minutes > 24*60 {
		minutes = 120
	}
	since := time.Now().UTC().Add(-time.Duration(minutes) * time.Minute)
	if bl != nil && bl.IsSet() {
		bt := bl.AtTime()
		if bt.After(since) {
			since = bt
		}
	}

	ids := make([]string, 0, len(CanonicalTen))
	for _, c := range CanonicalTen {
		ids = append(ids, c.ID)
	}

	out := &KlineResponse{
		IntervalSec: intervalSec,
		Minutes:     minutes,
		GeneratedAt: time.Now().UTC(),
		Agents:      make([]AgentKline, 0, len(ids)),
	}

	var totalRate float64
	var topRate float64
	var topID, topName string

	for _, id := range ids {
		display := names[id]
		if display == "" {
			display = id
		}
		candles, cumLine, lastTotal, err := s.agentCandles(id, intervalSec, since, bl)
		if err != nil {
			continue
		}
		rate := candleRatePerMin(candles, intervalSec)
		ak := AgentKline{
			AgentID: id, DisplayName: display, Candles: candles, CumLine: cumLine,
			LastTotal: lastTotal, RatePerMin: rate,
		}
		out.Agents = append(out.Agents, ak)
		totalRate += rate
		if rate > topRate {
			topRate = rate
			topID = id
			topName = display
		}
	}

	sort.Slice(out.Agents, func(i, j int) bool {
		return out.Agents[i].RatePerMin > out.Agents[j].RatePerMin
	})

	hotShare := 0.0
	if totalRate > 0 && topRate > 0 {
		hotShare = (topRate / totalRate) * 100
	}
	out.Market = KlineMarketSnapshot{
		TopMoverID: topID, TopMoverName: topName, TopMoverRate: topRate,
		TotalRatePerMin: totalRate, HotSharePct: hotShare,
	}
	return out, nil
}

func (s *SnapshotStore) agentCandles(agentID string, intervalSec int, since time.Time, bl *SessionBaseline) ([]Candle, []CumPoint, int64, error) {
	sinceStr := since.UTC().Format(time.RFC3339)
	rows, err := s.db.Query(`
SELECT collected_at, total_tokens
FROM usage_snapshots
WHERE agent_id = ? AND scope = 'canonical' AND collected_at >= ?
ORDER BY collected_at ASC
`, agentID, sinceStr)
	if err != nil {
		return nil, nil, 0, err
	}
	defer rows.Close()

	type pt struct {
		t     time.Time
		total int64
	}
	var points []pt
	for rows.Next() {
		var ts string
		var total int64
		if rows.Scan(&ts, &total) != nil {
			continue
		}
		tm, err := time.Parse(time.RFC3339Nano, ts)
		if err != nil {
			tm, _ = time.Parse(time.RFC3339, ts)
		}
		points = append(points, pt{t: tm.UTC(), total: total})
	}
	if len(points) == 0 {
		return []Candle{}, []CumPoint{}, 0, nil
	}

	base := int64(0)
	if bl != nil && bl.IsSet() {
		base = bl.BaseFor(agentID)
	}

	type bucket struct {
		deltas []float64
		open   float64
		high   float64
		low    float64
		close  float64
		init   bool
	}
	buckets := map[int64]*bucket{}
	var cumLine []CumPoint
	var lastTotal int64 = base

	for _, p := range points {
		sessionCum := float64(clampNonNeg(p.total - base))
		d := float64(p.total - lastTotal)
		if d < 0 {
			d = 0
		}
		cumBefore := sessionCum - d
		if cumBefore < 0 {
			cumBefore = 0
		}
		lastTotal = p.total

		ts := p.t.Unix()
		cumLine = append(cumLine, CumPoint{T: ts, Cum: sessionCum})

		key := ts / int64(intervalSec) * int64(intervalSec)
		b, ok := buckets[key]
		if !ok {
			b = &bucket{}
			buckets[key] = b
		}
		if !b.init {
			b.init = true
			b.open = cumBefore
			b.high = sessionCum
			b.low = cumBefore
			b.close = sessionCum
		} else {
			if sessionCum > b.high {
				b.high = sessionCum
			}
			if cumBefore < b.low {
				b.low = cumBefore
			}
			b.close = sessionCum
		}
		b.deltas = append(b.deltas, d)
	}

	keys := make([]int64, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	candles := make([]Candle, 0, len(keys))
	for _, k := range keys {
		b := buckets[k]
		d := b.deltas
		if len(d) == 0 {
			continue
		}
		var vol int64
		for _, x := range d {
			vol += int64(x)
		}
		candles = append(candles, Candle{
			T: k, Open: b.open, High: b.high, Low: b.low, Close: b.close, Volume: vol,
		})
	}
	lastRaw := points[len(points)-1].total
	sessionTotal := clampNonNeg(lastRaw - base)
	return candles, cumLine, sessionTotal, nil
}

func candleRatePerMin(candles []Candle, intervalSec int) float64 {
	if len(candles) == 0 || intervalSec <= 0 {
		return 0
	}
	n := len(candles)
	start := n - 3
	if start < 0 {
		start = 0
	}
	var sumVol int64
	for i := start; i < n; i++ {
		sumVol += candles[i].Volume
	}
	buckets := float64(n - start)
	if buckets == 0 {
		return 0
	}
	minutes := (float64(intervalSec) * buckets) / 60.0
	if minutes <= 0 {
		return 0
	}
	return float64(sumVol) / minutes
}

func applyRunningToKline(resp *KlineResponse, summary GlobalSummary) {
	if resp == nil {
		return
	}
	running := map[string]bool{}
	for _, a := range summary.Agents {
		running[a.AgentID] = a.Running
	}
	n := 0
	for _, a := range summary.Agents {
		if a.Running {
			n++
		}
	}
	resp.Market.ActiveRunning = n
	for i := range resp.Agents {
		if running[resp.Agents[i].AgentID] {
			// marker for UI via separate field — extend AgentKline
		}
	}
}

// AgentKlineMeta attaches live summary fields when serving API.
type AgentKlineLive struct {
	AgentKline
	Running     bool   `json:"running"`
	Status      string `json:"status"`
	TotalTokens int64  `json:"total_tokens"`
	SharePct    float64 `json:"share_pct"`
}

type KlineLiveResponse struct {
	KlineResponse
	LiveAgents []AgentKlineLive `json:"live_agents"`
	Session    SessionInfo      `json:"session"`
}

func buildKlineLive(intervalSec, minutes int, state *MonitorState) (*KlineLiveResponse, error) {
	if state == nil || state.snapshots == nil {
		return nil, fmt.Errorf("snapshots not ready")
	}
	names := map[string]string{}
	disp := state.getDisplaySummary()
	for _, a := range disp.Agents {
		names[a.AgentID] = a.DisplayName
	}
	base, err := state.snapshots.KlineAllCanonical(intervalSec, minutes, names, state.baseline)
	if err != nil {
		return nil, err
	}
	applyRunningToKline(base, disp.GlobalSummary)

	byID := map[string]AgentUsage{}
	var grand int64
	for _, a := range disp.Agents {
		byID[a.AgentID] = a
		grand += a.TotalTokens
	}

	live := make([]AgentKlineLive, 0, len(base.Agents))
	for _, ak := range base.Agents {
		u := byID[ak.AgentID]
		patchKlineFromLiveSummary(&ak, u, base.IntervalSec)
		share := 0.0
		if grand > 0 {
			share = (float64(u.TotalTokens) / float64(grand)) * 100
		}
		live = append(live, AgentKlineLive{
			AgentKline:  ak,
			Running:     u.Running,
			Status:      u.Status,
			TotalTokens: u.TotalTokens,
			SharePct:    share,
		})
	}
	return &KlineLiveResponse{KlineResponse: *base, LiveAgents: live, Session: disp.Session}, nil
}

func roundTokenRate(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*10) / 10
}