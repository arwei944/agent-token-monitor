package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAdapterTraeWorkLogsHaveTokens(t *testing.T) {
	home := os.Getenv("USERPROFILE")
	if home == "" {
		t.Skip("no USERPROFILE")
	}
	logs := filepath.Join(home, "AppData", "Roaming", "TRAE SOLO CN", "logs")
	u := adapterTraeAIModuleLogs(logs, "work", "TRAE Work CN")
	if u.APICalls < 1 {
		t.Fatalf("expected api_calls, got %+v", u)
	}
	if u.TotalTokens <= 0 {
		t.Fatalf("expected total_tokens > 0, got %+v", u)
	}
}