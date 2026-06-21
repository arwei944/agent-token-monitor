package main

import "testing"

func TestComposeCollectWorkHasTokens(t *testing.T) {
	g := composeCollect("test-trace")
	var work *AgentUsage
	for i := range g.Agents {
		if g.Agents[i].AgentID == "work" {
			work = &g.Agents[i]
			break
		}
	}
	if work == nil {
		t.Fatal("work agent missing")
	}
	if work.TotalTokens <= 0 && work.InputTokens <= 0 {
		t.Fatalf("work tokens empty: %+v", *work)
	}
	t.Logf("work total=%d input=%d api_calls=%d", work.TotalTokens, work.InputTokens, work.APICalls)
	if work.TotalTokens <= 134700 {
		t.Fatalf("expected work > 134700 after SOLO Lite timing scan, got %d", work.TotalTokens)
	}
}