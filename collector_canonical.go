package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

func composeCollectCanonicalTen(traceID string, steps *[]ExecutionStep) []AgentUsage {
	home := userHome()
	initCanonicalPaths(home)
	// OpenCode desktop path uses LOCALAPPDATA
	for i := range CanonicalTen {
		if CanonicalTen[i].ID == "opencode" {
			CanonicalTen[i].InstallPath = filepath.Join(localAppData(), "Programs", "@opencode-aidesktop", "OpenCode.exe")
		}
	}

	var out []AgentUsage
	projects := filepath.Join(home, ".claude", "projects")

	for _, c := range CanonicalTen {
		u := adapterCanonicalPresence(c)
		u.Running = atomProcessRunning(c.ProcessNames)

		switch c.ID {
		case "opencode":
			oc := adapterOpenCodeDB(filepath.Join(home, ".local", "share", "opencode", "opencode.db"))
			oc.AgentID = "opencode"
			oc.DisplayName = "OpenCode"
			oc.Running = u.Running
			u = mergeUsage(u, oc)
		case "claude":
			rich := adapterClaudeProjectsJSONL(projects, "claude", "Claude Code", func(rel string) bool {
				return !strings.Contains(strings.ToLower(rel), "codeg")
			})
			rich.Running = u.Running
			u = mergeUsage(u, rich)
		case "codeg":
			rich := adapterClaudeProjectsJSONL(projects, "codeg", "codeg", func(rel string) bool {
				return strings.Contains(strings.ToLower(rel), "codeg")
			})
			rich.Running = u.Running
			u = mergeUsage(u, rich)
		case "grok":
			grokHome := filepath.Join(home, ".grok")
			rich := adapterGrokUnifiedLog(grokHome)
			rich.Running = atomProcessRunning(c.ProcessNames)
			base := adapterGrokPresence(grokHome)
			base.Running = rich.Running
			u = mergeUsage(base, rich)
		case "trae":
			logs := filepath.Join(home, "AppData", "Roaming", "Trae CN", "logs")
			rich := adapterTraeAIModuleLogs(logs, "trae", "Trae CN")
			rich.Running = u.Running
			u = mergeUsage(u, rich)
			if u.Sessions == 0 {
				u.Sessions = countTraeWorkDirs(filepath.Join(home, ".trae-cn"))
			}
		case "work":
			logs := filepath.Join(home, "AppData", "Roaming", "TRAE SOLO CN", "logs")
			rich := adapterTraeAIModuleLogs(logs, "work", "TRAE Work CN")
			rich.Running = u.Running
			u = mergeUsage(u, rich)
			w := adapterTraeWorkSessions(filepath.Join(home, ".trae-cn", "work"), "work", "TRAE Work CN")
			if w.Sessions > u.Sessions {
				u.Sessions = w.Sessions
			}
			if u.SourcePath == "" && w.SourcePath != "" {
				u.SourcePath = w.SourcePath
			}
		case "mimo":
			dbPath := filepath.Join(home, ".local", "share", "mimocode", "mimocode.db")
			rich := adapterMimoSQLite(dbPath)
			rich.Running = u.Running
			u = mergeUsage(u, rich)
		case "freebuff":
			rich := adapterFreebuffManicode(filepath.Join(home, ".config", "manicode"))
			rich.Running = u.Running
			u = mergeUsage(u, rich)
		case "tabbit":
			rich := adapterTabbitStorage(filepath.Join(home, "AppData", "Local", "Tabbit"))
			rich.Running = u.Running
			u = mergeUsage(u, rich)
		case "devin":
			rich := adapterDevinSessionsDB(filepath.Join(home, "AppData", "Roaming", "Devin", "cli", "sessions.db"))
			rich.Running = u.Running
			u = mergeUsage(u, rich)
		case "hermes":
			rich := adapterHermesCanonical("hermes", "Hermes Agent")
			rich.Running = u.Running
			u = mergeUsage(u, rich)
		}

		if !atomPathExists(c.InstallPath) && c.InstallPath != "" {
			u.Status = "missing"
			u.LastError = "安装路径不存在: " + c.InstallPath
		}

		out = append(out, u)
		*steps = append(*steps, ExecutionStep{
			TraceID: traceID, Unit: UnitAdapter, Action: "监控权威智能体",
			Detail: u.DisplayName + " status=" + u.Status + " running=" + boolStr(u.Running) + " total=" + fmtInt64(u.TotalTokens),
			Timestamp: time.Now().UTC(),
		})
	}
	return out
}

func countTraeWorkDirs(traeRoot string) int {
	entries, err := os.ReadDir(traeRoot)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() {
			n++
		}
	}
	return n
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}