package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func startHTTPServer(state *MonitorState, addr string, staticDir string) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/summary", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(state.getDisplaySummary())
	})
	mux.HandleFunc("/api/baseline/reset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		raw := state.getSummary()
		if state.baseline != nil {
			_ = state.baseline.ResetFromSummary(raw, state.snapshots)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(state.getDisplaySummary())
	})
	mux.HandleFunc("/api/trends", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if state.snapshots == nil {
			_ = json.NewEncoder(w).Encode([]DailyTrendRow{})
			return
		}
		rows, err := state.snapshots.DailyTrends(14)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(rows)
	})
	mux.HandleFunc("/api/kline", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		interval := 60
		minutes := 120
		if v, err := strconv.Atoi(r.URL.Query().Get("interval")); err == nil && v >= 5 {
			interval = v
		}
		if v, err := strconv.Atoi(r.URL.Query().Get("minutes")); err == nil && v > 0 {
			minutes = v
		}
		resp, err := buildKlineLive(interval, minutes, state)
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		resp.Market.TopMoverRate = roundTokenRate(resp.Market.TopMoverRate)
		resp.Market.TotalRatePerMin = roundTokenRate(resp.Market.TotalRatePerMin)
		for i := range resp.LiveAgents {
			resp.LiveAgents[i].RatePerMin = roundTokenRate(resp.LiveAgents[i].RatePerMin)
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	mux.HandleFunc("/api/refresh", func(w http.ResponseWriter, r *http.Request) {
		trace := time.Now().UTC().Format("20060102T150405")
		s := composeCollect(trace)
		state.setSummary(s)
		if state.snapshots != nil {
			_ = state.snapshots.RecordSummary(s)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(s)
	})
	mux.HandleFunc("/api/versions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(state.versions)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	registerUDFRoutes(mux, state)

	mux.HandleFunc("/charting_library/", chartingLibraryHandler(staticDir))
	mux.HandleFunc("/datafeeds/", datafeedsHandler(staticDir))

	fs := http.FileServer(http.Dir(staticDir))
	mux.Handle("/", fs)

	return http.ListenAndServe(addr, mux)
}

func loadVersions(path string) []VersionEntry {
	b, err := os.ReadFile(path)
	if err != nil {
		return []VersionEntry{{File: "versions.json", Version: "0.0.0", Updated: time.Now().UTC().Format(time.RFC3339)}}
	}
	var v []VersionEntry
	if json.Unmarshal(b, &v) == nil {
		return v
	}
	return nil
}

func defaultVersions(root string) []VersionEntry {
	return []VersionEntry{
		{File: "index.html", Version: "redirect-charting", Updated: "2026-06-21"},
		{File: "server.go", Version: "1.0.0", Updated: "2026-06-21"},
		{File: "collector.go", Version: "1.0.0", Updated: "2026-06-21"},
		{File: "adapters.go", Version: "1.0.0", Updated: "2026-06-21"},
		{File: "types.go", Version: "1.0.0", Updated: "2026-06-21"},
		{File: "main.go", Version: "1.0.0", Updated: "2026-06-21"},
		{File: filepath.Join(root, "agent-token-monitor.exe"), Version: "1.0.0", Updated: "2026-06-21"},
	}
}