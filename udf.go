package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// TradingView UDF (Universal Data Feed) — maps session Token kline to Charting Library.
// Spec: https://www.tradingview.com/charting-library-docs/latest/connecting_data/UDF/

func registerUDFRoutes(mux *http.ServeMux, state *MonitorState) {
	mux.HandleFunc("/udf/config", udfConfig)
	mux.HandleFunc("/udf/time", udfTime)
	mux.HandleFunc("/udf/symbols", func(w http.ResponseWriter, r *http.Request) {
		udfSymbols(w, r, state)
	})
	mux.HandleFunc("/udf/search", func(w http.ResponseWriter, r *http.Request) {
		udfSearch(w, r, state)
	})
	mux.HandleFunc("/udf/history", func(w http.ResponseWriter, r *http.Request) {
		udfHistory(w, r, state)
	})
}

func udfWriteJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	_ = json.NewEncoder(w).Encode(v)
}

// udfResolutions is the single source for config + per-symbol resolution lists.
var udfResolutions = []string{"10S", "15S", "30S", "1", "2", "3", "5", "15", "30", "45", "60", "120", "240", "1D"}

func udfConfig(w http.ResponseWriter, _ *http.Request) {
	udfWriteJSON(w, map[string]any{
		"supported_resolutions":    udfResolutions,
	"supports_group_request":   false,
	"supports_marks":           false,
	"supports_search":          true,
	"supports_timescale_marks": false,
	"supports_time":            true,
	"has_seconds":              true,
	"exchanges": []map[string]string{
			{"value": "AGENTS", "name": "Canonical Agents", "desc": "本机 11 智能体"},
		},
		"symbols_types": []map[string]string{
			{"name": "Token", "value": "token"},
		},
	})
}

func udfTime(w http.ResponseWriter, _ *http.Request) {
	udfWriteJSON(w, time.Now().UTC().Unix())
}

func canonicalByID(id string) (CanonicalAgent, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, c := range CanonicalTen {
		if c.ID == id {
			return c, true
		}
	}
	return CanonicalAgent{}, false
}

func udfSymbolInfo(agent CanonicalAgent, mode string) map[string]any {
	full := udfFullName(agent.ID, mode)
	desc := agent.DisplayName + " · 会话 Token 总消耗（单位 M）"
	if mode == "rate" {
		desc = agent.DisplayName + " · 消耗速率（K Token/分）"
	}
	if mode == "vol" {
		desc = agent.DisplayName + " · Token消耗（K/周期）"
	}
	return map[string]any{
		"name":                   full,
		"full_name":              full,
		"ticker":                 agent.ID,
		"description":            desc,
		"type":                   "crypto",
		"format":                 "price",
		"session":                "24x7",
		"timezone":               "Asia/Shanghai",
		"exchange":               "AGENTS",
		"listed_exchange":        "AGENTS",
		"minmov":                 1,
		"pricescale":             100,
		"has_intraday":           true,
		"has_seconds":            true,
		"seconds_multipliers":    []string{"10", "15", "30"},
		"has_daily":              true,
		"has_weekly_and_monthly": false,
		"has_volume":             true,
		"supported_resolutions":  udfResolutions,
		"intraday_multipliers":   []string{"1", "2", "3", "5", "15", "30", "45", "60", "120", "240"},
		"volume_precision":       0,
		"data_status":            "streaming",
		"currency_code":          "TOK",
	}
}

func udfSymbols(w http.ResponseWriter, r *http.Request, _ *MonitorState) {
	sym := strings.TrimSpace(r.URL.Query().Get("symbol"))
	if sym == "" {
		http.Error(w, "symbol required", http.StatusBadRequest)
		return
	}
	agent, mode, ok := udfParseFullSymbol(sym)
	if !ok {
		udfWriteJSON(w, map[string]string{"s": "error", "errmsg": "unknown symbol"})
		return
	}
	udfWriteJSON(w, udfSymbolInfo(agent, mode))
}

func udfSearch(w http.ResponseWriter, r *http.Request, _ *MonitorState) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("query")))
	limit := 30
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 && v <= 50 {
		limit = v
	}
	type row struct {
		Symbol      string `json:"symbol"`
		FullName    string `json:"full_name"`
		Description string `json:"description"`
		Exchange    string `json:"exchange"`
		Ticker      string `json:"ticker"`
		Type        string `json:"type"`
	}
	var out []row
	for _, c := range CanonicalTen {
		if q != "" && !strings.Contains(strings.ToLower(c.ID), q) && !strings.Contains(strings.ToLower(c.DisplayName), q) {
			continue
		}
		out = append(out, row{
			Symbol:      "AGENTS:" + c.ID,
			FullName:    "AGENTS:" + c.ID,
			Description: c.DisplayName,
			Exchange:    "AGENTS",
			Ticker:      c.ID,
			Type:        "token",
		})
		if len(out) >= limit {
			break
		}
	}
	udfWriteJSON(w, out)
}

func parseUDFResolution(res string) (intervalSec int, ok bool) {
	res = strings.TrimSpace(res)
	if res == "" {
		return 60, true
	}
	if strings.HasSuffix(strings.ToUpper(res), "S") {
		sec, err := strconv.Atoi(strings.TrimSuffix(strings.ToUpper(res), "S"))
		if err != nil || sec < 5 {
			return 0, false
		}
		return sec, true
	}
	if strings.HasSuffix(strings.ToUpper(res), "D") {
		return 86400, true
	}
	min, err := strconv.Atoi(res)
	if err != nil || min < 1 {
		return 0, false
	}
	return min * 60, true
}

func udfHistory(w http.ResponseWriter, r *http.Request, state *MonitorState) {
	if state == nil || state.snapshots == nil {
		udfWriteJSON(w, map[string]string{"s": "no_data"})
		return
	}
	sym := strings.TrimSpace(r.URL.Query().Get("symbol"))
	agent, mode, ok := udfParseFullSymbol(sym)
	if !ok {
		udfWriteJSON(w, map[string]string{"s": "error", "errmsg": "unknown symbol"})
		return
	}
	res := r.URL.Query().Get("resolution")
	intervalSec, ok := parseUDFResolution(res)
	if !ok {
		udfWriteJSON(w, map[string]string{"s": "error", "errmsg": "bad resolution"})
		return
	}
	toStr := r.URL.Query().Get("to")
	fromStr := r.URL.Query().Get("from")
	countbackStr := r.URL.Query().Get("countback")

	var toUnix int64 = time.Now().UTC().Unix()
	if toStr != "" {
		if v, err := strconv.ParseInt(toStr, 10, 64); err == nil && v > 0 {
			toUnix = v
		}
	}
	var fromUnix int64
	if countbackStr != "" {
		cb, _ := strconv.Atoi(countbackStr)
		if cb < 1 {
			cb = 100
		}
		if cb > 5000 {
			cb = 5000
		}
		fromUnix = toUnix - int64(cb*intervalSec)
	} else if fromStr != "" {
		fromUnix, _ = strconv.ParseInt(fromStr, 10, 64)
	} else {
		fromUnix = toUnix - int64(240*intervalSec)
	}
	if fromUnix < 0 {
		fromUnix = 0
	}
	anchor := udfSessionAnchor1655(time.Now().UTC())
	if fromUnix < anchor {
		fromUnix = anchor
	}

	since := time.Unix(fromUnix, 0).UTC()
	if state.baseline != nil && state.baseline.IsSet() {
		bt := state.baseline.AtTime().UTC()
		if bt.After(since) {
			since = bt.Add(-time.Duration(intervalSec*5) * time.Second)
		}
	}
	candles, _, _, err := state.snapshots.agentCandles(agent.ID, intervalSec, since, state.baseline)
	if err != nil {
		udfWriteJSON(w, map[string]string{"s": "error", "errmsg": err.Error()})
		return
	}
	if len(candles) == 0 {
		candles = udfSeedBars(state, agent.ID, intervalSec, toUnix, mode)
	}
	candles = udfPatchLiveCandles(state, agent.ID, intervalSec, mode, candles, toUnix)
	if mode == "total" {
		candles = udfFixCumulativeCandles(candles, udfDisplaySessionTotal(state, agent.ID))
	}

	var ts []int64
	var o, h, l, c []float64
	var vol []int64
	for _, bar := range candles {
		if bar.Open != bar.Open || bar.High != bar.High || bar.Low != bar.Low || bar.Close != bar.Close {
			continue
		}
		barEnd := bar.T + int64(intervalSec)
		if barEnd <= fromUnix {
			continue
		}
		if bar.T > toUnix+int64(intervalSec) {
			continue
		}
		if !udfBarAllowedAfter1655(bar.T, time.Now().UTC()) {
			continue
		}
		bo, bh, bl, bc := udfMainOHLC(bar, mode, intervalSec)
		ts = append(ts, bar.T)
		o = append(o, bo)
		h = append(h, bh)
		l = append(l, bl)
		c = append(c, bc)
		vol = append(vol, bar.Volume)
	}
	if len(ts) == 0 {
		candles = udfSeedBars(state, agent.ID, intervalSec, toUnix, mode)
		for _, bar := range candles {
			if !udfBarAllowedAfter1655(bar.T, time.Now().UTC()) {
				continue
			}
			bo, bh, bl, bc := udfMainOHLC(bar, mode, intervalSec)
			ts = append(ts, bar.T)
			o = append(o, bo)
			h = append(h, bh)
			l = append(l, bl)
			c = append(c, bc)
			vol = append(vol, bar.Volume)
		}
	}
	if len(ts) == 0 {
		udfWriteJSON(w, map[string]string{"s": "no_data"})
		return
	}
	udfWriteJSON(w, map[string]any{
		"s": "ok",
		"t": ts,
		"o": o,
		"h": h,
		"l": l,
		"c": c,
		"v": vol,
	})
}

const udfTokenScale = 1_000_000.0 // OHLC 以百万 (M) 为单位供 Charting 竖轴显示

func udfToM(v float64) float64 {
	return v / udfTokenScale
}

func udfSeedBars(state *MonitorState, agentID string, intervalSec int, toUnix int64, mode string) []Candle {
	if state == nil {
		return nil
	}
	disp := state.getDisplaySummary()
	var total int64
	for _, a := range disp.Agents {
		if a.AgentID == agentID {
			total = a.TotalTokens
			break
		}
	}
	bucket := toUnix / int64(intervalSec) * int64(intervalSec)
	if mode == "rate" || mode == "vol" {
		return []Candle{{T: bucket, Open: 0, High: 0, Low: 0, Close: 0, Volume: 0}}
	}
	if total <= 0 {
		return nil
	}
	v := float64(total)
	return []Candle{{T: bucket, Open: v, High: v, Low: v, Close: v, Volume: 0}}
}

// udfAgentListSorted for diagnostics.
func udfAgentListSorted() []string {
	ids := make([]string, 0, len(CanonicalTen))
	for _, c := range CanonicalTen {
		ids = append(ids, c.ID)
	}
	sort.Strings(ids)
	return ids
}