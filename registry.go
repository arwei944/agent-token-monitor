package main

import (
	"path/filepath"
)

// CanonicalTen is the user's monitored agent roster (fixed order for dashboard).
var CanonicalTen = []CanonicalAgent{
	{ID: "mimo", DisplayName: "MiMo", InstallPath: `D:\Program Files\MiMo-Code\mimo.exe`, DataPath: "", ProcessNames: []string{"mimo.exe"}},
	{ID: "freebuff", DisplayName: "freebuff", InstallPath: "", DataPath: "", ProcessNames: []string{"freebuff.exe"}},
	{ID: "opencode", DisplayName: "OpenCode", InstallPath: "", DataPath: "", ProcessNames: []string{"OpenCode.exe", "opencode-desktop"}},
	{ID: "claude", DisplayName: "Claude Code", InstallPath: "", DataPath: "", ProcessNames: []string{"claude.exe"}},
	{ID: "codeg", DisplayName: "codeg", InstallPath: "", DataPath: "", ProcessNames: []string{"codeg.exe", "codeg-mcp.exe"}},
	{ID: "tabbit", DisplayName: "Tabbit", InstallPath: `D:\Program Files\Tabbit\Application\Tabbit.exe`, DataPath: "", ProcessNames: []string{"Tabbit.exe"}},
	{ID: "grok", DisplayName: "grok", InstallPath: "", DataPath: "", ProcessNames: []string{"grok.exe"}},
	{ID: "devin", DisplayName: "Devin", InstallPath: `D:\Program Files\Devin\Devin.exe`, DataPath: "", ProcessNames: []string{"Devin.exe"}},
	{ID: "trae", DisplayName: "Trae CN", InstallPath: `D:\Program Files\Trae CN\Trae CN.exe`, DataPath: "", ProcessNames: []string{"Trae CN.exe"}},
	{ID: "work", DisplayName: "TRAE Work CN", InstallPath: `D:\Program Files\TRAE SOLO CN\TRAE SOLO CN.exe`, DataPath: "", ProcessNames: []string{"TRAE SOLO CN.exe"}},
	{ID: "hermes", DisplayName: "Hermes Agent", InstallPath: "", DataPath: "", ProcessNames: []string{"Hermes.exe"}},
}

type CanonicalAgent struct {
	ID           string
	DisplayName  string
	InstallPath  string
	DataPath     string
	ProcessNames []string
}

func initCanonicalPaths(home string) {
	for i := range CanonicalTen {
		switch CanonicalTen[i].ID {
		case "freebuff":
			CanonicalTen[i].DataPath = joinHome(home, `.config`, `manicode`)
			if CanonicalTen[i].InstallPath == "" {
				CanonicalTen[i].InstallPath = joinHome(home, `.config`, `manicode`, `freebuff.exe`)
			}
		case "opencode":
			CanonicalTen[i].DataPath = joinHome(home, `.local`, `share`, `opencode`, `opencode.db`)
			CanonicalTen[i].InstallPath = joinHome(home, `AppData`, `Local`, `Programs`, `@opencode-aidesktop`, `OpenCode.exe`)
		case "claude", "codeg":
			CanonicalTen[i].DataPath = joinHome(home, `.claude`, `projects`)
		case "grok":
			CanonicalTen[i].DataPath = joinHome(home, `.grok`)
			CanonicalTen[i].InstallPath = joinHome(home, `.grok`, `bin`, `grok.exe`)
		case "mimo":
			CanonicalTen[i].DataPath = joinHome(home, `.local`, `share`, `mimocode`, `mimocode.db`)
		case "tabbit":
			CanonicalTen[i].DataPath = joinHome(home, `AppData`, `Local`, `Tabbit`)
		case "devin":
			CanonicalTen[i].DataPath = joinHome(home, `AppData`, `Roaming`, `Devin`, `cli`, `sessions.db`)
		case "trae":
			CanonicalTen[i].DataPath = joinHome(home, `.trae-cn`)
		case "work":
			CanonicalTen[i].DataPath = joinHome(home, `.trae-cn`, `work`)
		case "hermes":
			CanonicalTen[i].DataPath = joinHome(home, `AppData`, `Local`, `hermes`, `state.db`)
			CanonicalTen[i].InstallPath = joinHome(home, `AppData`, `Local`, `hermes`)
		}
	}
}

func joinHome(home string, parts ...string) string {
	all := append([]string{home}, parts...)
	return filepath.Join(all...)
}