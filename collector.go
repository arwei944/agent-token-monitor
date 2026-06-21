package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type MonitorState struct {
	mu        sync.RWMutex
	summary   GlobalSummary
	versions  []VersionEntry
	snapshots *SnapshotStore
	baseline  *SessionBaseline
}

func (s *MonitorState) setSummary(g GlobalSummary) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.summary = g
}

func (s *MonitorState) getSummary() GlobalSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.summary
}

// Composer: run full collection pipeline
func composeCollect(traceID string) GlobalSummary {
	steps := []ExecutionStep{{
		TraceID: traceID, Unit: UnitComposer, Action: "采集启动", Detail: "权威智能体(11) + 补充源", Timestamp: time.Now().UTC(),
	}}

	canonical := composeCollectCanonicalTen(traceID, &steps)
	var supplemental []AgentUsage

	// Supplemental only: live desktop log tail + 9router (Hermes state.db is on main table)

	livePath := filepath.Join(localAppData(), "hermes", "logs", "desktop.log")
	live := adapterHermesDesktopLog(livePath)
	if live.Status == "ok" {
		supplemental = append(supplemental, live)
	}

	nine := adapterNineRouterUsage()
	if nine.Status == "ok" {
		supplemental = append(supplemental, nine)
	}

	var inSum, outSum, tot int64
	var usd float64
	sumAgents := append(append([]AgentUsage{}, canonical...), supplemental...)
	for _, a := range sumAgents {
		if a.Status != "ok" && a.TotalTokens == 0 {
			continue
		}
		if a.TotalTokens == 0 && a.Status == "no_tokens" {
			continue
		}
		inSum += a.InputTokens
		outSum += a.OutputTokens
		tot += a.TotalTokens
		usd += a.EstimatedUSD
	}

	steps = append(steps, ExecutionStep{TraceID: traceID, Unit: UnitPort, Action: "校验汇总", Detail: "canonical=" + fmtInt(len(canonical)) + " supplemental=" + fmtInt(len(supplemental)), Timestamp: time.Now().UTC()})

	return GlobalSummary{
		CollectedAt:        time.Now().UTC(),
		AgentCount:         len(canonical) + len(supplemental),
		CanonicalCount:     len(canonical),
		InputTokens:        inSum,
		OutputTokens:       outSum,
		TotalTokens:        tot,
		EstimatedUSD:       usd,
		Agents:             canonical,
		SupplementalAgents: supplemental,
		Steps:              steps,
	}
}

func adapterHermesDesktopLog(path string) AgentUsage {
	u := AgentUsage{
		AgentID:     "hermes:desktop-live",
		DisplayName: "Hermes 桌面实时(日志)",
		SourcePath:  path,
		Status:      "ok",
		CollectedAt: time.Now().UTC(),
	}
	f, err := os.Open(path)
	if err != nil {
		u.Status = "missing"
		u.LastError = err.Error()
		return u
	}
	defer f.Close()

	// Read last ~2MB for usage events
	info, _ := f.Stat()
	offset := int64(0)
	if info != nil && info.Size() > 2*1024*1024 {
		offset = info.Size() - 2*1024*1024
	}
	_, _ = f.Seek(offset, 0)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)

	type usagePayload struct {
		Input  int64 `json:"input"`
		Output int64 `json:"output"`
		Total  int64 `json:"total"`
		Prompt int64 `json:"prompt"`
		Completion int64 `json:"completion"`
		CostUSD float64 `json:"cost_usd"`
		Calls int64 `json:"calls"`
	}
	seen := 0
	for sc.Scan() {
		line := sc.Text()
		if !strings.Contains(line, `"usage"`) {
			continue
		}
		idx := strings.Index(line, `{"jsonrpc"`)
		if idx < 0 {
			continue
		}
		var evt struct {
			Params struct {
				Payload struct {
					Usage usagePayload `json:"usage"`
				} `json:"payload"`
			} `json:"params"`
		}
		if json.Unmarshal([]byte(line[idx:]), &evt) != nil {
			continue
		}
		up := evt.Params.Payload.Usage
		if up.Total == 0 && up.Prompt == 0 && up.Input == 0 {
			continue
		}
		in := up.Input
		if in == 0 {
			in = up.Prompt
		}
		out := up.Output
		if out == 0 {
			out = up.Completion
		}
		u.InputTokens += in
		u.OutputTokens += out
		if up.Total > 0 {
			u.TotalTokens += up.Total
		} else {
			u.TotalTokens += in + out
		}
		u.EstimatedUSD += up.CostUSD
		u.APICalls += up.Calls
		if up.Calls == 0 {
			u.APICalls++
		}
		seen++
	}
	u.Sessions = seen
	if seen == 0 {
		u.Status = "ok"
		u.LastError = "日志窗口内无 usage 事件(历史仍以 state.db 为准)"
	}
	return u
}

func asFloat(v any) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case int:
		return float64(t)
	case int64:
		return float64(t)
	default:
		return 0
	}
}

func fmtInt(n int) string {
	if n < 0 {
		return "0"
	}
	return strings.TrimSpace(strings.ReplaceAll(jsonNumber(int64(n)), `"`, ""))
}

func fmtInt64(n int64) string {
	return jsonNumber(n)
}

func jsonNumber(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}