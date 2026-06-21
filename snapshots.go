package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// SnapshotStore persists poll history for daily trend charts (phuryn/tokdash style).
type SnapshotStore struct {
	db *sql.DB
}

func openSnapshotStore(root string) (*SnapshotStore, error) {
	path := filepath.Join(root, "data", "monitor_snapshots.db")
	if err := ensureDir(filepath.Dir(path)); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &SnapshotStore{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	_ = repairHermesDoubleCountSnapshots(s)
	return s, nil
}

func ensureDir(p string) error {
	return os.MkdirAll(p, 0755)
}

func (s *SnapshotStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *SnapshotStore) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS usage_snapshots (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  collected_at TEXT NOT NULL,
  scope TEXT NOT NULL,
  agent_id TEXT NOT NULL,
  display_name TEXT,
  total_tokens INTEGER NOT NULL DEFAULT 0,
  input_tokens INTEGER NOT NULL DEFAULT 0,
  output_tokens INTEGER NOT NULL DEFAULT 0,
  cache_read_tokens INTEGER NOT NULL DEFAULT 0,
  estimated_usd REAL NOT NULL DEFAULT 0,
  running INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_snapshots_time ON usage_snapshots(collected_at);
CREATE INDEX IF NOT EXISTS idx_snapshots_agent ON usage_snapshots(agent_id, collected_at);
`)
	return err
}

func (s *SnapshotStore) RecordSummary(g GlobalSummary) error {
	if s == nil || s.db == nil {
		return nil
	}
	ts := g.CollectedAt.UTC().Format(time.RFC3339Nano)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	insert := func(scope string, list []AgentUsage) error {
		for _, a := range list {
			run := 0
			if a.Running {
				run = 1
			}
			_, err := tx.Exec(
				`INSERT INTO usage_snapshots (collected_at, scope, agent_id, display_name, total_tokens, input_tokens, output_tokens, cache_read_tokens, estimated_usd, running)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				ts, scope, a.AgentID, a.DisplayName, a.TotalTokens, a.InputTokens, a.OutputTokens, a.CacheRead, a.EstimatedUSD, run,
			)
			if err != nil {
				return err
			}
		}
		return nil
	}
	if err := insert("canonical", g.Agents); err != nil {
		return err
	}
	if err := insert("supplemental", g.SupplementalAgents); err != nil {
		return err
	}
	return tx.Commit()
}

// AgentRawTotalAtOrBefore returns the latest snapshot total at or before t (UTC).
func (s *SnapshotStore) AgentRawTotalAtOrBefore(agentID string, t time.Time) (int64, bool) {
	if s == nil || s.db == nil {
		return 0, false
	}
	cutoff := t.UTC().Format(time.RFC3339Nano)
	row := s.db.QueryRow(
		`SELECT total_tokens FROM usage_snapshots WHERE agent_id=? AND collected_at<=? ORDER BY collected_at DESC LIMIT 1`,
		agentID, cutoff,
	)
	var tot int64
	if err := row.Scan(&tot); err != nil {
		return 0, false
	}
	return tot, true
}

type DailyTrendRow struct {
	DateKey     string           `json:"date"`
	TotalTokens int64            `json:"total_tokens"`
	ByAgent     map[string]int64 `json:"by_agent"`
}

func (s *SnapshotStore) DailyTrends(days int) ([]DailyTrendRow, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("snapshot store unavailable")
	}
	if days <= 0 || days > 90 {
		days = 14
	}
	since := time.Now().UTC().AddDate(0, 0, -days).Format("2006-01-02")

	rows, err := s.db.Query(`
SELECT substr(collected_at, 1, 10) AS day_key, agent_id, MAX(total_tokens) AS peak
FROM usage_snapshots
WHERE substr(collected_at, 1, 10) >= ?
GROUP BY day_key, agent_id
ORDER BY day_key ASC
`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byDay := map[string]*DailyTrendRow{}
	order := []string{}
	for rows.Next() {
		var day, agent string
		var peak int64
		if rows.Scan(&day, &agent, &peak) != nil {
			continue
		}
		row, ok := byDay[day]
		if !ok {
			row = &DailyTrendRow{DateKey: day, ByAgent: map[string]int64{}}
			byDay[day] = row
			order = append(order, day)
		}
		row.ByAgent[agent] = peak
		row.TotalTokens += peak
	}
	out := make([]DailyTrendRow, 0, len(order))
	for _, d := range order {
		out = append(out, *byDay[d])
	}
	return out, nil
}

// PurgeBefore deletes snapshot rows strictly before t (used on session zero reset).
func (s *SnapshotStore) PurgeBefore(t time.Time) error {
	if s == nil || s.db == nil {
		return nil
	}
	_, err := s.db.Exec(`DELETE FROM usage_snapshots WHERE collected_at < ?`, t.UTC().Format(time.RFC3339Nano))
	return err
}