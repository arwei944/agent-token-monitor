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

func udfSymbolInfo(agent CanonicalAgent) map[string]any {
	full := "AGENTS:" + agent.ID
	return map[string]any{
		"name":                   full,
		"full_name":              full,
		"ticker":                 agent.ID,
		"description":            agent.DisplayName + " · 会话 Token 总消耗（主图 OHLC）",
		"type":                   "crypto",
		"session":                "24x7",
		"timezone":               "Etc/UTC",
		"exchange":               "AGENTS",
		"listed_exchange":        "AGENTS",
		"minmov":                 1000000,
		"pricescale":             1000000,
		"has_intraday":           true,
		"has_seconds":            true,
		"seconds_multipliers":    []string{"10", "15", "30"},
		"has_daily":              true,
		"has_weekly_and_monthly": false,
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
	// Allow AGENTS:hermes or hermes
	if i := strings.LastIndex(sym, ":"); i >= 0 {
		sym = sym[i+1:]
	}
	agent, ok := canonicalByID(sym)
	if !ok {
		udfWriteJSON(w, map[string]string{"s": "error", "errmsg": "unknown symbol"})
		return
	}
	udfWriteJSON(w, udfSymbolInfo(agent))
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
	if i := strings.LastIndex(sym, ":"); i >= 0 {
		sym = sym[i+1:]
	}
	agent, ok := canonicalByID(sym)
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

	since := time.Unix(fromUnix, 0).UTC()
	candles, _, _, err := state.snapshots.agentCandles(agent.ID, intervalSec, since, state.baseline)
	if err != nil {
		udfWriteJSON(w, map[string]string{"s": "error", "errmsg": err.Error()})
		return
	}

	var ts []int64
	var o, h, l, c []float64
	var vol []int64
	for _, bar := range candles {
		if bar.T >= toUnix {
			continue
		}
		if bar.T < fromUnix {
			continue
		}
		ts = append(ts, bar.T)
		o = append(o, bar.Open)
		h = append(h, bar.High)
		l = append(l, bar.Low)
		c = append(c, bar.Close)
		vol = append(vol, bar.Volume)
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

// udfAgentListSorted for diagnostics.
func udfAgentListSorted() []string {
	ids := make([]string, 0, len(CanonicalTen))
	for _, c := range CanonicalTen {
		ids = append(ids, c.ID)
	}
	sort.Strings(ids)
	return ids
}