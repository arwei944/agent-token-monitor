package main

import (
	"bufio"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func adapterClaudeProjectsJSONL(projectsRoot, agentID, displayName string, pathFilter func(rel string) bool) AgentUsage {
	u := AgentUsage{
		AgentID:     agentID,
		DisplayName: displayName,
		SourcePath:  projectsRoot,
		Status:      "ok",
		CollectedAt: time.Now().UTC(),
	}
	if _, err := os.Stat(projectsRoot); err != nil {
		u.Status = "missing"
		u.LastError = "未找到 Claude 项目目录"
		return u
	}
	_ = filepath.WalkDir(projectsRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".jsonl") {
			return nil
		}
		rel, _ := filepath.Rel(projectsRoot, p)
		if pathFilter != nil && !pathFilter(rel) {
			return nil
		}
		in, out, events := scanJSONLUsage(p)
		u.InputTokens += in
		u.OutputTokens += out
		u.Sessions += events
		return nil
	})
	u.TotalTokens = u.InputTokens + u.OutputTokens
	if u.Sessions == 0 {
		u.Status = "no_tokens"
		u.LastError = "项目日志中暂无 usage 字段（已监控安装与进程）"
	}
	return u
}

func scanJSONLUsage(path string) (input, output int64, events int) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 256*1024), 4*1024*1024)
	for sc.Scan() {
		var o map[string]any
		if json.Unmarshal(sc.Bytes(), &o) != nil {
			continue
		}
		u := extractUsageMap(o)
		if u == nil {
			if msg, ok := o["message"].(map[string]any); ok {
				u = extractUsageMap(msg)
			}
		}
		if u == nil {
			continue
		}
		events++
		input += int64(asFloat(u["input_tokens"]) + asFloat(u["prompt_tokens"]))
		output += int64(asFloat(u["output_tokens"]) + asFloat(u["completion_tokens"]))
	}
	return input, output, events
}

func extractUsageMap(o map[string]any) map[string]any {
	if u, ok := o["usage"].(map[string]any); ok {
		return u
	}
	return nil
}

func adapterCanonicalPresence(c CanonicalAgent) AgentUsage {
	u := AgentUsage{
		AgentID:     c.ID,
		DisplayName: c.DisplayName,
		SourcePath:  c.DataPath,
		Status:      "no_tokens",
		CollectedAt: time.Now().UTC(),
		Running:     atomProcessRunning(c.ProcessNames),
	}
	if c.InstallPath != "" {
		if u.SourcePath == "" {
			u.SourcePath = c.InstallPath
		}
		if !atomPathExists(c.InstallPath) {
			u.Status = "missing"
			u.LastError = "安装路径不存在"
			return u
		}
	}
	if c.DataPath != "" && !atomPathExists(c.DataPath) {
		if u.Status != "missing" {
			u.LastError = "数据目录未创建（可能尚未首次运行）"
		}
	}
	if u.LastError == "" {
		u.LastError = "暂无本地 Token 汇总库，仅监控安装/运行状态"
	}
	return u
}

func adapterGrokPresence(dataRoot string) AgentUsage {
	u := adapterCanonicalPresence(CanonicalAgent{
		ID: "grok", DisplayName: "grok", DataPath: dataRoot,
		ProcessNames: []string{"grok.exe"},
		InstallPath:  filepath.Join(dataRoot, "bin", "grok.exe"),
	})
	sessionsDir := filepath.Join(dataRoot, "sessions")
	count := 0
	_ = filepath.WalkDir(sessionsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		if strings.EqualFold(d.Name(), "chat_history.jsonl") {
			count++
		}
		return nil
	})
	u.Sessions = count
	return u
}

func adapterTraeWorkSessions(workRoot string, agentID, displayName string) AgentUsage {
	u := AgentUsage{
		AgentID:     agentID,
		DisplayName: displayName,
		SourcePath:  workRoot,
		Status:      "ok",
		CollectedAt: time.Now().UTC(),
		LastError:   "",
	}
	if _, err := os.Stat(workRoot); err != nil {
		u.LastError = "Work 数据目录未创建"
		return u
	}
	entries, err := os.ReadDir(workRoot)
	if err == nil {
		u.Sessions = len(entries)
	}
	return u
}

func mergeUsage(base AgentUsage, rich AgentUsage) AgentUsage {
	run := base.Running
	if rich.Running {
		run = true
	}
	if rich.AgentID != "" && rich.AgentID == base.AgentID {
		if rich.SourcePath != "" {
			base.SourcePath = rich.SourcePath
		}
		base.InputTokens = rich.InputTokens
		base.OutputTokens = rich.OutputTokens
		base.CacheRead = rich.CacheRead
		base.CacheWrite = rich.CacheWrite
		base.Reasoning = rich.Reasoning
		base.TotalTokens = rich.TotalTokens
		if rich.TotalTokens == 0 {
			base.TotalTokens = rich.InputTokens + rich.OutputTokens + rich.CacheRead + rich.CacheWrite + rich.Reasoning
		}
		base.EstimatedUSD = rich.EstimatedUSD
		base.APICalls = rich.APICalls
		if rich.Sessions > 0 {
			base.Sessions = rich.Sessions
		}
		if rich.Status != "" {
			base.Status = rich.Status
		}
		if rich.LastError != "" {
			base.LastError = rich.LastError
		} else if rich.Status == "ok" && rich.TotalTokens > 0 {
			base.LastError = ""
		}
	}
	base.Running = run
	return base
}