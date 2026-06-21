package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// SessionBaseline: all displayed token totals and K-lines are relative to this point ("从零").
type SessionBaseline struct {
	mu            sync.RWMutex
	path          string
	At            time.Time        `json:"baseline_at"`
	Totals        map[string]int64 `json:"totals"` // agent_id -> raw total at baseline
	Anchor0630Day string           `json:"anchor_0630_day,omitempty"`
}

func openBaseline(root string) (*SessionBaseline, error) {
	p := filepath.Join(root, "data", "session_baseline.json")
	b := &SessionBaseline{path: p, Totals: map[string]int64{}}
	_ = b.load()
	return b, nil
}

func (b *SessionBaseline) load() error {
	if b == nil {
		return nil
	}
	raw, err := os.ReadFile(b.path)
	if err != nil {
		return err
	}
	var snap struct {
		At            time.Time         `json:"baseline_at"`
		Totals        map[string]int64  `json:"totals"`
		Anchor0630Day string            `json:"anchor_0630_day"`
	}
	if json.Unmarshal(raw, &snap) != nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.At = snap.At
	b.Anchor0630Day = snap.Anchor0630Day
	if snap.Totals != nil {
		b.Totals = snap.Totals
	}
	return nil
}

func (b *SessionBaseline) save() error {
	if b == nil {
		return nil
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	payload := struct {
		At            time.Time        `json:"baseline_at"`
		Totals        map[string]int64 `json:"totals"`
		Anchor0630Day string           `json:"anchor_0630_day,omitempty"`
	}{At: b.At, Totals: b.Totals, Anchor0630Day: b.Anchor0630Day}
	body, _ := json.MarshalIndent(payload, "", "  ")
	_ = os.MkdirAll(filepath.Dir(b.path), 0755)
	return os.WriteFile(b.path, body, 0644)
}

func (b *SessionBaseline) IsSet() bool {
	if b == nil {
		return false
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	return !b.At.IsZero()
}

func (b *SessionBaseline) AtTime() time.Time {
	if b == nil {
		return time.Time{}
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.At
}

func (b *SessionBaseline) BaseFor(agentID string) int64 {
	if b == nil {
		return 0
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.Totals[agentID]
}

// ResetFromSummary sets baseline and purges snapshots (user「会话归零」).
func (b *SessionBaseline) ResetFromSummary(raw GlobalSummary, snap *SnapshotStore) error {
	if b == nil {
		return nil
	}
	if err := b.applyBaselineTotals(raw); err != nil {
		return err
	}
	if snap != nil {
		_ = snap.PurgeBefore(time.Now().UTC())
	}
	dayKey, _ := bjtDayKey0630(time.Now().UTC())
	b.mu.Lock()
	b.Anchor0630Day = dayKey
	b.mu.Unlock()
	return b.save()
}

// InitFromSummaryIfUnset sets baseline on first run without deleting snapshot history.
func (b *SessionBaseline) InitFromSummaryIfUnset(raw GlobalSummary) error {
	if b == nil || b.IsSet() {
		return nil
	}
	return b.applyBaselineTotals(raw)
}

func (b *SessionBaseline) applyBaselineTotals(raw GlobalSummary) error {
	totals := map[string]int64{}
	for _, a := range raw.Agents {
		totals[a.AgentID] = a.TotalTokens
	}
	now := time.Now().UTC()
	b.mu.Lock()
	b.At = now
	b.Totals = totals
	b.mu.Unlock()
	return b.save()
}

// Log-scanned agents report cumulative totals from disk; session baseline must not zero them.
var baselineExemptAgents = map[string]bool{
	"work": true,
	"trae": true,
}

// RebaseAgentsFromSummary sets baseline totals for given agents to current raw (display starts at 0).
func (b *SessionBaseline) RebaseAgentsFromSummary(g GlobalSummary, agentIDs []string) error {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	if b.Totals == nil {
		b.Totals = map[string]int64{}
	}
	if b.At.IsZero() {
		b.At = time.Now().UTC()
	}
	byID := map[string]int64{}
	for _, a := range g.Agents {
		byID[a.AgentID] = a.TotalTokens
	}
	for _, id := range agentIDs {
		if v, ok := byID[id]; ok {
			b.Totals[id] = v
		}
	}
	b.mu.Unlock()
	return b.save()
}

func applyBaselineToSummary(raw GlobalSummary, b *SessionBaseline) GlobalSummary {
	if b == nil || !b.IsSet() {
		return raw
	}
	out := raw
	out.Agents = make([]AgentUsage, len(raw.Agents))
	var inSum, outSum, totalSum int64
	var usdSum float64
	for i, a := range raw.Agents {
		if baselineExemptAgents[a.AgentID] {
			out.Agents[i] = a
			inSum += a.InputTokens
			outSum += a.OutputTokens
			totalSum += a.TotalTokens
			usdSum += a.EstimatedUSD
			continue
		}
		base := b.BaseFor(a.AgentID)
		na := a
		na.TotalTokens = clampNonNeg(a.TotalTokens - base)
		if a.TotalTokens > 0 {
			ratio := float64(na.TotalTokens) / float64(a.TotalTokens)
			na.InputTokens = int64(float64(a.InputTokens) * ratio)
			na.OutputTokens = int64(float64(a.OutputTokens) * ratio)
			na.CacheRead = int64(float64(a.CacheRead) * ratio)
			na.EstimatedUSD = a.EstimatedUSD * ratio
		} else {
			na.InputTokens, na.OutputTokens, na.CacheRead = 0, 0, 0
			na.EstimatedUSD = 0
		}
		out.Agents[i] = na
		inSum += na.InputTokens
		outSum += na.OutputTokens
		totalSum += na.TotalTokens
		usdSum += na.EstimatedUSD
	}
	out.InputTokens = inSum
	out.OutputTokens = outSum
	out.TotalTokens = totalSum
	out.EstimatedUSD = usdSum
	return out
}

func clampNonNeg(v int64) int64 {
	if v < 0 {
		return 0
	}
	return v
}

type SessionInfo struct {
	BaselineAt string `json:"baseline_at"`
	Zeroed     bool   `json:"zeroed"`
}

type SummaryResponse struct {
	GlobalSummary
	Session SessionInfo `json:"session"`
}

func (s *MonitorState) getDisplaySummary() SummaryResponse {
	raw := s.getSummary()
	zeroed := applyBaselineToSummary(raw, s.baseline)
	si := SessionInfo{Zeroed: s.baseline != nil && s.baseline.IsSet()}
	if s.baseline != nil && s.baseline.IsSet() {
		si.BaselineAt = s.baseline.AtTime().Format(time.RFC3339)
	}
	return SummaryResponse{GlobalSummary: zeroed, Session: si}
}