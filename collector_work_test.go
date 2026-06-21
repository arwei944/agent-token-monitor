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
}