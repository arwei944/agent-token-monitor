package main

import (
	"database/sql"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// --- Port: validate DB readable ---
func portOpenSQLite(path string) (*sql.DB, error) {
	if path == "" {
		return nil, fmt.Errorf("empty path")
	}
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// --- Adapter: Hermes state.db ---
func adapterHermesDB(path string, profile string) AgentUsage {
	usage := AgentUsage{
		AgentID:     "hermes:" + profile,
		DisplayName: "Hermes (" + profile + ")",
		SourcePath:  path,
		Status:      "ok",
		CollectedAt: time.Now().UTC(),
	}
	db, err := portOpenSQLite(path)
	if err != nil {
		usage.Status = "missing"
		usage.LastError = err.Error()
		return usage
	}
	defer db.Close()

	row := db.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(input_tokens),0),
		       COALESCE(SUM(output_tokens),0),
		       COALESCE(SUM(cache_read_tokens),0),
		       COALESCE(SUM(cache_write_tokens),0),
		       COALESCE(SUM(reasoning_tokens),0),
		       COALESCE(SUM(api_call_count),0),
		       COALESCE(SUM(estimated_cost_usd),0)
		FROM sessions`)
	var est float64
	err = row.Scan(&usage.Sessions, &usage.InputTokens, &usage.OutputTokens,
		&usage.CacheRead, &usage.CacheWrite, &usage.Reasoning, &usage.APICalls, &est)
	if err != nil {
		usage.Status = "error"
		usage.LastError = err.Error()
		return usage
	}
	usage.EstimatedUSD = est
	usage.TotalTokens = usage.InputTokens + usage.OutputTokens + usage.CacheRead + usage.CacheWrite + usage.Reasoning
	return usage
}

// adapterHermesCanonical aggregates all Hermes profile state.db into one main-table row.
func adapterHermesCanonical(agentID, displayName string) AgentUsage {
	paths := atomDiscoverHermesDBs()
	if len(paths) == 0 {
		u := AgentUsage{
			AgentID: agentID, DisplayName: displayName, Status: "missing",
			LastError: "未找到 Hermes state.db", CollectedAt: time.Now().UTC(),
		}
		return u
	}
	var out AgentUsage
	for i, h := range paths {
		part := adapterHermesDB(h.Path, h.Profile)
		part.AgentID = agentID
		part.DisplayName = displayName
		if i == 0 {
			out = part
			continue
		}
		out.InputTokens += part.InputTokens
		out.OutputTokens += part.OutputTokens
		out.CacheRead += part.CacheRead
		out.CacheWrite += part.CacheWrite
		out.Reasoning += part.Reasoning
		out.TotalTokens += part.TotalTokens
		out.EstimatedUSD += part.EstimatedUSD
		out.APICalls += part.APICalls
		out.Sessions += part.Sessions
		if out.SourcePath != "" {
			out.SourcePath += "; "
		}
		out.SourcePath += part.SourcePath
		if part.Status == "error" {
			out.Status = part.Status
			out.LastError = part.LastError
		}
	}
	if out.Status == "" {
		out.Status = "ok"
	}
	return out
}

// hermesStateDBRelAllowed returns false for auto-backup trees that duplicate cumulative totals.
func hermesStateDBRelAllowed(rel string) bool {
	parts := strings.Split(rel, string(os.PathSeparator))
	for _, seg := range parts {
		if strings.EqualFold(seg, "state-snapshots") {
			return false
		}
	}
	return true
}

// --- Adapter: OpenCode opencode.db ---
func adapterOpenCodeDB(path string) AgentUsage {
	usage := AgentUsage{
		AgentID:     "opencode",
		DisplayName: "OpenCode",
		SourcePath:  path,
		Status:      "ok",
		CollectedAt: time.Now().UTC(),
	}
	db, err := portOpenSQLite(path)
	if err != nil {
		usage.Status = "missing"
		usage.LastError = err.Error()
		return usage
	}
	defer db.Close()

	row := db.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(tokens_input),0),
		       COALESCE(SUM(tokens_output),0),
		       COALESCE(SUM(tokens_cache_read),0),
		       COALESCE(SUM(tokens_cache_write),0),
		       COALESCE(SUM(tokens_reasoning),0),
		       COALESCE(SUM(cost),0)
		FROM session`)
	var cost float64
	err = row.Scan(&usage.Sessions, &usage.InputTokens, &usage.OutputTokens,
		&usage.CacheRead, &usage.CacheWrite, &usage.Reasoning, &cost)
	if err != nil {
		usage.Status = "error"
		usage.LastError = err.Error()
		return usage
	}
	usage.EstimatedUSD = cost
	usage.TotalTokens = usage.InputTokens + usage.OutputTokens + usage.CacheRead + usage.CacheWrite + usage.Reasoning
	return usage
}

// Atom: discover Hermes state.db paths
func atomDiscoverHermesDBs() []struct{ Path, Profile string } {
	root := filepath.Join(localAppData(), "hermes")
	var out []struct{ Path, Profile string }
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		if strings.EqualFold(d.Name(), "state.db") {
			if rel, e := filepath.Rel(root, p); e == nil {
				if !hermesStateDBRelAllowed(rel) {
					return nil
				}
			}
			profile := "default"
			if rel, e := filepath.Rel(root, p); e == nil {
				parts := strings.Split(rel, string(os.PathSeparator))
				if len(parts) >= 3 && parts[0] == "profiles" {
					profile = parts[1]
				}
			}
			out = append(out, struct{ Path, Profile string }{p, profile})
		}
		return nil
	})
	return out
}