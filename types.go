package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Unit names for 4-primitive observation protocol.
const (
	UnitAtom      = "Atom"
	UnitPort      = "Port"
	UnitAdapter   = "Adapter"
	UnitComposer  = "Composer"
)

type ExecutionStep struct {
	TraceID   string    `json:"trace_id"`
	Unit      string    `json:"unit"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail"`
	Timestamp time.Time `json:"timestamp"`
}

type AgentUsage struct {
	AgentID       string  `json:"agent_id"`
	DisplayName   string  `json:"display_name"`
	SourcePath    string  `json:"source_path"`
	Sessions      int     `json:"sessions"`
	InputTokens   int64   `json:"input_tokens"`
	OutputTokens  int64   `json:"output_tokens"`
	CacheRead     int64   `json:"cache_read_tokens"`
	CacheWrite    int64   `json:"cache_write_tokens"`
	Reasoning     int64   `json:"reasoning_tokens"`
	TotalTokens   int64   `json:"total_tokens"`
	APICalls      int64   `json:"api_calls"`
	EstimatedUSD  float64 `json:"estimated_usd"`
	Status        string  `json:"status"` // ok | missing | error | no_tokens
	LastError     string  `json:"last_error,omitempty"`
	Running       bool    `json:"running"`
	CollectedAt   time.Time `json:"collected_at"`
}

type GlobalSummary struct {
	CollectedAt        time.Time    `json:"collected_at"`
	AgentCount         int          `json:"agent_count"`
	CanonicalCount     int          `json:"canonical_count"`
	InputTokens        int64        `json:"input_tokens"`
	OutputTokens       int64        `json:"output_tokens"`
	TotalTokens        int64        `json:"total_tokens"`
	EstimatedUSD       float64      `json:"estimated_usd"`
	Agents             []AgentUsage `json:"agents"`
	SupplementalAgents []AgentUsage `json:"supplemental_agents,omitempty"`
	Steps              []ExecutionStep `json:"steps"`
}

type VersionEntry struct {
	File    string `json:"file"`
	Version string `json:"version"`
	Updated string `json:"updated"`
}

func userHome() string {
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return h
	}
	return `C:\Users\Administrator`
}

func localAppData() string {
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		return v
	}
	return filepath.Join(userHome(), "AppData", "Local")
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}