package main

import (
	"log"
	"time"
)

// repairHermesDoubleCountSnapshots fixes one-shot 2× inflation when a Hermes
// state-snapshots/.../state.db was accidentally summed with the live state.db.
func repairHermesDoubleCountSnapshots(snap *SnapshotStore) error {
	if snap == nil || snap.db == nil {
		return nil
	}
	rows, err := snap.db.Query(`SELECT collected_at, total_tokens FROM usage_snapshots WHERE agent_id='hermes' ORDER BY collected_at`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type point struct {
		at    time.Time
		total int64
	}
	var series []point
	for rows.Next() {
		var at string
		var tot int64
		if err := rows.Scan(&at, &tot); err != nil {
			return err
		}
		t, _ := time.Parse(time.RFC3339Nano, at)
		if t.IsZero() {
			t, _ = time.Parse(time.RFC3339, at)
		}
		series = append(series, point{at: t, total: tot})
	}
	if len(series) < 2 {
		return nil
	}

	var jumpAt time.Time
	var offset int64
	for i := 1; i < len(series); i++ {
		prev, cur := series[i-1].total, series[i].total
		if prev <= 0 || cur <= prev {
			continue
		}
		delta := cur - prev
		// Classic duplicate DB: new total ≈ 2× previous in one poll.
		if cur >= prev*19/10 && cur <= prev*21/10 && delta >= prev*9/10 && delta <= prev*11/10 {
			jumpAt = series[i].at
			offset = delta
			break
		}
	}
	if offset <= 0 || jumpAt.IsZero() {
		return nil
	}

	res, err := snap.db.Exec(
		`UPDATE usage_snapshots SET total_tokens = total_tokens - ?, input_tokens = CASE WHEN input_tokens > ? THEN input_tokens - ? ELSE input_tokens END, output_tokens = CASE WHEN output_tokens > ? THEN output_tokens - ? ELSE output_tokens END WHERE agent_id='hermes' AND collected_at >= ?`,
		offset, offset/2, offset/2, offset/2, offset/2, jumpAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n > 0 {
		log.Printf("repaired hermes snapshot 2× inflation: offset=%d from %s (%d rows)", offset, jumpAt.Format(time.RFC3339), n)
	}
	return nil
}