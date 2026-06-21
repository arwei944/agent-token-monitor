package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func adapterNineRouterUsage() AgentUsage {
	u := adapterNineRouterSQLite()
	if u.Status == "ok" && (u.TotalTokens > 0 || u.APICalls > 0) {
		return u
	}
	jsonU := adapterNineRouterUsageJSON()
	if jsonU.Status == "ok" {
		return jsonU
	}
	if u.Status == "ok" || u.SourcePath != "" {
		if jsonU.LastError != "" {
			u.LastError = strings.TrimSpace(u.LastError + "; " + jsonU.LastError)
		}
		return u
	}
	return jsonU
}

func adapterNineRouterSQLite() AgentUsage {
	path := filepath.Join(userHome(), "AppData", "Roaming", "9router", "db", "data.sqlite")
	u := AgentUsage{
		AgentID:     "9router:usageHistory",
		DisplayName: "9router MITM (usageHistory)",
		SourcePath:  path,
		Status:      "missing",
		CollectedAt: time.Now().UTC(),
		LastError:   "data.sqlite 不可用",
	}
	db, err := portOpenSQLite(path)
	if err != nil {
		u.LastError = err.Error()
		return u
	}
	defer db.Close()

	var calls int64
	var pin, pout int64
	var cost float64
	err = db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(promptTokens),0), COALESCE(SUM(completionTokens),0), COALESCE(SUM(cost),0) FROM usageHistory`).Scan(&calls, &pin, &pout, &cost)
	if err != nil {
		u.Status = "error"
		u.LastError = err.Error()
		return u
	}
	u.Status = "ok"
	u.APICalls = calls
	u.Sessions = int(calls)
	u.InputTokens = pin
	u.OutputTokens = pout
	u.TotalTokens = pin + pout
	u.EstimatedUSD = cost
	if calls == 0 {
		u.LastError = "usageHistory 暂无记录（MITM 开启后 Tabbit/浏览器流量会写入）"
	} else {
		var providers []string
		rows, qerr := db.Query(`SELECT provider, COUNT(*) FROM usageHistory GROUP BY provider ORDER BY COUNT(*) DESC LIMIT 8`)
		if qerr == nil {
			defer rows.Close()
			for rows.Next() {
				var prov string
				var n int
				if rows.Scan(&prov, &n) == nil {
					providers = append(providers, fmt.Sprintf("%s×%d", prov, n))
				}
			}
		}
		u.LastError = "tokentap 思路：代理落盘 MITM → usageHistory"
		if len(providers) > 0 {
			u.LastError += " [" + strings.Join(providers, ", ") + "]"
		}
	}
	return u
}

func adapterNineRouterUsageJSON() AgentUsage {
	candidates := []string{
		filepath.Join(userHome(), ".9router", "usage.json"),
		filepath.Join(userHome(), "AppData", "Local", "9router", "usage.json"),
		filepath.Join("D:", "work", "opencode", "test", "9router-source", "usage.json"),
	}
	u := AgentUsage{
		AgentID:     "9router:proxy",
		DisplayName: "9router 代理 (usage.json)",
		Status:      "missing",
		CollectedAt: time.Now().UTC(),
	}
	for _, p := range candidates {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var raw map[string]any
		if json.Unmarshal(b, &raw) != nil {
			continue
		}
		u.SourcePath = p
		u.Status = "ok"
		u.InputTokens = int64(asFloat(raw["input_tokens"]) + asFloat(raw["prompt_tokens"]))
		u.OutputTokens = int64(asFloat(raw["output_tokens"]) + asFloat(raw["completion_tokens"]))
		u.TotalTokens = int64(asFloat(raw["total_tokens"]))
		if u.TotalTokens == 0 {
			u.TotalTokens = u.InputTokens + u.OutputTokens
		}
		u.EstimatedUSD = asFloat(raw["cost_usd"])
		u.Sessions = 1
		return u
	}
	u.LastError = "未找到 usage.json"
	return u
}