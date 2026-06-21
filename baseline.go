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
	mu     sync.RWMutex
	path   string
	At     time.Time         `json:"baseline_at"`
	Totals map[string]int64  `json:"totals"` // agent_id -> raw total at baseline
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
		At     time.Time         `json:"baseline_at"`
		Totals map[string]int64  `json:"totals"`
	}
	if json.Unmarshal(raw, &snap) != nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.At = snap.At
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
		At     time.Time        `json:"baseline_at"`
		Totals map[string]int64 `json:"totals"`
	}{At: b.At, Totals: b.Totals}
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

// ResetFromSummary sets baseline to current raw totals (display becomes 0) and trims old snapshots.
func (b *SessionBaseline) ResetFromSummary(raw GlobalSummary, snap *SnapshotStore) error {
	if b == nil {
		return nil
	}
	totals := map[string]int64{}
	for _, a := range raw.Agents {
		totals[a.AgentID] = a.TotalTokens
	}
	now := time.Now().UTC()
	b.mu.Lock()
	b.At = now
	b.Totals = totals
	b.mu.Unlock()
	if err := b.save(); err != nil {
		return err
	}
	if snap != nil {
		_ = snap.PurgeBefore(now)
	}
	return nil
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