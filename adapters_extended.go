package main

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	reTraeTokenCount = regexp.MustCompile(`token_count=Some\((\d+)\)`)
	reJSONPromptTok  = regexp.MustCompile(`"(?:prompt_tokens|input_tokens)"\s*:\s*(\d+)`)
	reJSONComplTok   = regexp.MustCompile(`"(?:completion_tokens|output_tokens)"\s*:\s*(\d+)`)
)

type freebuffIterKey struct{ run, iter string }

func adapterGrokUnifiedLog(grokHome string) AgentUsage {
	logPath := filepath.Join(grokHome, "logs", "unified.jsonl")
	u := AgentUsage{
		AgentID:     "grok",
		DisplayName: "grok",
		SourcePath:  logPath,
		Status:      "ok",
		CollectedAt: time.Now().UTC(),
	}
	f, err := os.Open(logPath)
	if err != nil {
		u.Status = "no_tokens"
		u.LastError = "未找到 unified.jsonl"
		return u
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 256*1024), 8*1024*1024)
	for sc.Scan() {
		var o struct {
			Msg string         `json:"msg"`
			Ctx map[string]any `json:"ctx"`
		}
		if json.Unmarshal(sc.Bytes(), &o) != nil || o.Msg != "shell.turn.inference_done" {
			continue
		}
		u.InputTokens += int64(asFloat(o.Ctx["prompt_tokens"]))
		u.OutputTokens += int64(asFloat(o.Ctx["completion_tokens"]))
		u.CacheRead += int64(asFloat(o.Ctx["cached_prompt_tokens"]))
		u.Reasoning += int64(asFloat(o.Ctx["reasoning_tokens"]))
		u.APICalls++
	}
	u.Sessions = int(u.APICalls)
	u.TotalTokens = u.InputTokens + u.OutputTokens + u.CacheRead + u.Reasoning
	if u.APICalls == 0 {
		u.Status = "no_tokens"
		u.LastError = "unified.jsonl 中暂无 inference_done 事件"
	}
	return u
}

func adapterFreebuffManicode(root string) AgentUsage {
	u := AgentUsage{
		AgentID:     "freebuff",
		DisplayName: "freebuff",
		SourcePath:  root,
		Status:      "ok",
		CollectedAt: time.Now().UTC(),
	}
	if _, err := os.Stat(root); err != nil {
		u.Status = "missing"
		u.LastError = "manicode 目录不存在"
		return u
	}
	type iterKey = freebuffIterKey
	seen := map[iterKey]bool{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() || !strings.EqualFold(d.Name(), "log.jsonl") {
			return nil
		}
		in, out, ev := scanFreebuffLog(p, seen)
		u.InputTokens += in
		u.OutputTokens += out
		u.Sessions += ev
		return nil
	})
	u.TotalTokens = u.InputTokens + u.OutputTokens
	if u.Sessions == 0 && u.TotalTokens == 0 {
		u.Status = "no_tokens"
		u.LastError = "log.jsonl 暂无 contextTokenCount"
	} else {
		u.LastError = "manicode log.jsonl 累计（每轮 iteration 去重，近实时追加）"
	}
	return u
}

func scanFreebuffLog(path string, seen map[freebuffIterKey]bool) (input, output int64, events int) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 128*1024), 4*1024*1024)
	for sc.Scan() {
		var o struct {
			Data json.RawMessage `json:"data"`
		}
		if json.Unmarshal(sc.Bytes(), &o) != nil || len(o.Data) == 0 {
			continue
		}
		var d map[string]any
		if json.Unmarshal(o.Data, &d) != nil {
			continue
		}
		if tc := d["tokenCount"]; tc != nil {
			output += int64(asFloat(tc))
		}
		if _, ok := d["contextTokenCount"]; !ok {
			continue
		}
		if _, ok := d["iteration"]; !ok {
			continue
		}
		k := freebuffIterKey{run: fmtAnyString(d["runId"]), iter: fmtAnyString(d["iteration"])}
		if seen[k] {
			continue
		}
		seen[k] = true
		input += int64(asFloat(d["contextTokenCount"]))
		events++
	}
	return input, output, events
}

func fmtAnyString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strings.TrimSpace(jsonNumber(int64(t)))
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

func adapterDevinSessionsDB(path string) AgentUsage {
	u := AgentUsage{
		AgentID:     "devin",
		DisplayName: "Devin",
		SourcePath:  path,
		Status:      "ok",
		CollectedAt: time.Now().UTC(),
	}
	db, err := portOpenSQLite(path)
	if err != nil {
		u.Status = "no_tokens"
		u.LastError = "sessions.db 不可用: " + err.Error()
		return u
	}
	defer db.Close()

	var cnt int
	_ = db.QueryRow(`SELECT COUNT(*) FROM message_nodes`).Scan(&cnt)
	u.Sessions = cnt
	if cnt == 0 {
		u.LastError = "已连接 sessions.db，暂无消息（Token=0，近实时）"
		return u
	}

	rows, err := db.Query(`SELECT chat_message FROM message_nodes`)
	if err != nil {
		u.Status = "error"
		u.LastError = err.Error()
		return u
	}
	defer rows.Close()
	for rows.Next() {
		var raw sql.NullString
		if rows.Scan(&raw) != nil || !raw.Valid {
			continue
		}
		in, out := usageFromJSONBlob(raw.String)
		u.InputTokens += in
		u.OutputTokens += out
		if in+out > 0 {
			u.APICalls++
		}
	}
	u.TotalTokens = u.InputTokens + u.OutputTokens
	if u.TotalTokens == 0 {
		u.LastError = "message_nodes 无 usage 字段（已统计 " + fmtInt(cnt) + " 条消息）"
	}
	return u
}

func usageFromJSONBlob(s string) (in, out int64) {
	var o any
	if json.Unmarshal([]byte(s), &o) != nil {
		return scanRegexUsage([]byte(s))
	}
	walkUsage(o, &in, &out)
	return in, out
}

func walkUsage(v any, in, out *int64) {
	switch t := v.(type) {
	case map[string]any:
		if u, ok := t["usage"].(map[string]any); ok {
			*in += int64(asFloat(u["input_tokens"]) + asFloat(u["prompt_tokens"]))
			*out += int64(asFloat(u["output_tokens"]) + asFloat(u["completion_tokens"]))
		}
		for _, k := range []string{"input_tokens", "prompt_tokens"} {
			if x, ok := t[k]; ok {
				*in += int64(asFloat(x))
			}
		}
		for _, k := range []string{"output_tokens", "completion_tokens"} {
			if x, ok := t[k]; ok {
				*out += int64(asFloat(x))
			}
		}
		for _, child := range t {
			walkUsage(child, in, out)
		}
	case []any:
		for _, child := range t {
			walkUsage(child, in, out)
		}
	}
}

func scanRegexUsage(b []byte) (in, out int64) {
	for _, m := range reJSONPromptTok.FindAllSubmatch(b, -1) {
		in += parseIntBytes(m[1])
	}
	for _, m := range reJSONComplTok.FindAllSubmatch(b, -1) {
		out += parseIntBytes(m[1])
	}
	return in, out
}

func parseIntBytes(b []byte) int64 {
	var n int64
	for _, c := range b {
		if c < '0' || c > '9' {
			continue
		}
		n = n*10 + int64(c-'0')
	}
	return n
}

func adapterTraeAIModuleLogs(logsRoot, agentID, displayName string) AgentUsage {
	u := AgentUsage{
		AgentID:     agentID,
		DisplayName: displayName,
		SourcePath:  logsRoot,
		Status:      "ok",
		CollectedAt: time.Now().UTC(),
	}
	if _, err := os.Stat(logsRoot); err != nil {
		u.Status = "no_tokens"
		u.LastError = "日志目录不存在"
		return u
	}
	var hits int64
	_ = filepath.WalkDir(logsRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		name := strings.ToLower(d.Name())
		if !strings.HasSuffix(name, ".log") {
			return nil
		}
		in, out, ev := scanTraeAgentLog(p)
		u.InputTokens += in
		u.OutputTokens += out
		hits += ev
		return nil
	})
	u.APICalls = hits
	if hits > 0 {
		u.Sessions = int(hits)
	}
	u.TotalTokens = u.InputTokens + u.OutputTokens
	if u.TotalTokens == 0 {
		u.Status = "ok"
		u.LastError = "近实时 5s 轮询 Trae 日志；当前累计 0"
	} else {
		u.LastError = "Trae 日志 token_count/JSON（近实时追加）"
	}
	return u
}

func scanTraeAgentLog(path string) (input, output int64, events int64) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 256*1024), 8*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if m := reTraeTokenCount.FindSubmatch(line); len(m) == 2 {
			input += parseIntBytes(m[1])
			events++
		}
		pIn, pOut := scanRegexUsage(line)
		if pIn+pOut > 0 {
			input += pIn
			output += pOut
			events++
		}
	}
	return input, output, events
}

func adapterTabbitStorage(localRoot string) AgentUsage {
	u := AgentUsage{
		AgentID:     "tabbit",
		DisplayName: "Tabbit",
		SourcePath:  localRoot,
		Status:      "ok",
		CollectedAt: time.Now().UTC(),
	}
	if _, err := os.Stat(localRoot); err != nil {
		u.Status = "no_tokens"
		u.LastError = "Tabbit Local 目录不存在"
		return u
	}
	var files int
	_ = filepath.WalkDir(localRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		low := strings.ToLower(d.Name())
		if !(strings.HasSuffix(low, ".log") || strings.Contains(low, "leveldb") || strings.HasSuffix(low, ".ldb")) {
			return nil
		}
		info, e := d.Info()
		if e != nil || info.Size() <= 0 || info.Size() > 32*1024*1024 {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return nil
		}
		in, out := scanRegexUsage(b)
		if in+out == 0 {
			return nil
		}
		u.InputTokens += in
		u.OutputTokens += out
		files++
		return nil
	})
	u.Sessions = files
	u.TotalTokens = u.InputTokens + u.OutputTokens
	if u.TotalTokens == 0 {
		u.Status = "ok"
		u.LastError = "近实时 5s 轮询 Tabbit 存储；当前累计 0"
	} else {
		u.LastError = "Tabbit Local/IndexedDB 扫描（近实时）"
	}
	return u
}

func adapterMimoSQLite(dbPath string) AgentUsage {
	u := AgentUsage{
		AgentID:     "mimo",
		DisplayName: "MiMo",
		SourcePath:  dbPath,
		Status:      "ok",
		CollectedAt: time.Now().UTC(),
	}
	db, err := portOpenSQLite(dbPath)
	if err != nil {
		u.Status = "no_tokens"
		u.LastError = "mimocode.db 不可用: " + err.Error()
		return u
	}
	defer db.Close()

	rows, err := db.Query(`SELECT data FROM part`)
	if err != nil {
		u.Status = "error"
		u.LastError = err.Error()
		return u
	}
	defer rows.Close()

	var steps int
	for rows.Next() {
		var raw sql.NullString
		if rows.Scan(&raw) != nil || !raw.Valid {
			continue
		}
		var part struct {
			Type   string `json:"type"`
			Tokens struct {
				Input     int64 `json:"input"`
				Output    int64 `json:"output"`
				Reasoning int64 `json:"reasoning"`
				Cache     struct {
					Read  int64 `json:"read"`
					Write int64 `json:"write"`
				} `json:"cache"`
			} `json:"tokens"`
			Cost float64 `json:"cost"`
		}
		if json.Unmarshal([]byte(raw.String), &part) != nil || part.Type != "step-finish" {
			continue
		}
		u.InputTokens += part.Tokens.Input
		u.OutputTokens += part.Tokens.Output
		u.Reasoning += part.Tokens.Reasoning
		u.CacheRead += part.Tokens.Cache.Read
		u.CacheWrite += part.Tokens.Cache.Write
		u.EstimatedUSD += part.Cost
		steps++
	}
	u.Sessions = steps
	u.APICalls = int64(steps)
	u.TotalTokens = u.InputTokens + u.OutputTokens + u.CacheRead + u.CacheWrite + u.Reasoning
	if steps == 0 {
		u.Status = "ok"
		u.LastError = "近实时 5s 轮询 mimocode.db；当前累计 0"
	} else {
		u.LastError = "mimocode.db step-finish 累计（近实时写入）"
	}
	return u
}