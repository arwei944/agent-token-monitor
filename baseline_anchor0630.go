package main

import (
	"log"
	"path/filepath"
	"strings"
	"time"
)

// bjtDayKey0630 returns the BJT calendar date and 06:30 instant used as Claude/Codeg day anchor.
// Before today's 06:30 BJT, the active anchor is yesterday 06:30.
func bjtDayKey0630(now time.Time) (dayKey string, anchor time.Time) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.UTC
	}
	t := now.In(loc)
	y, m, d := t.Date()
	anchor = time.Date(y, m, d, 6, 30, 0, 0, loc)
	if t.Before(anchor) {
		anchor = anchor.AddDate(0, 0, -1)
	}
	dayKey = anchor.Format("2006-01-02")
	return dayKey, anchor
}

// EnsureClaudeCodegBaseline0630 pins claude/codeg to cumulative since 06:30 BJT; survives process restarts.
func (b *SessionBaseline) EnsureClaudeCodegBaseline0630(snap *SnapshotStore, now time.Time) error {
	if b == nil {
		return nil
	}
	dayKey, anchor := bjtDayKey0630(now)
	b.mu.RLock()
	locked := b.Anchor0630Day == dayKey
	b.mu.RUnlock()
	if locked {
		return nil
	}

	anchorUTC := anchor.UTC()
	projects := filepath.Join(userHome(), ".claude", "projects")

	b.mu.Lock()
	if b.Totals == nil {
		b.Totals = map[string]int64{}
	}
	if b.At.IsZero() {
		b.At = anchorUTC
	}

	type spec struct {
		id     string
		filter func(string) bool
	}
	for _, sp := range []spec{
		{"claude", nil},
		{"codeg", func(rel string) bool {
			low := strings.ToLower(rel)
			return strings.Contains(low, "code") || strings.Contains(low, "%2fcode")
		}},
	} {
		base, ok := int64(0), false
		if snap != nil {
			base, ok = snap.AgentRawTotalAtOrBefore(sp.id, anchorUTC)
		}
		if !ok {
			in, out := sumJSONLUsageBefore(projects, sp.filter, anchorUTC)
			base = in + out
		}
		b.Totals[sp.id] = base
		log.Printf("0630 baseline %s day=%s anchor=%s base=%d", sp.id, dayKey, anchor.Format(time.RFC3339), base)
	}
	b.Anchor0630Day = dayKey
	b.mu.Unlock()
	return b.save()
}