package main

import "testing"

func TestParseTraeSoloLiteLLMLine(t *testing.T) {
	line := []byte(`INFO TimingCostOriginEvent { data: "{\"name\":\"llm_raw_chat_v2\",\"server_processing_time\":12345}" } trace`)
	in, out, ev := parseTraeSoloLiteLLMLine(line)
	if ev != 1 || in != 12345 || out != 0 {
		t.Fatalf("got in=%d out=%d ev=%d", in, out, ev)
	}
}

func TestExtractTraeTimingCostJSON(t *testing.T) {
	_, ok := extractTraeTimingCostJSON([]byte("no timing"))
	if ok {
		t.Fatal("expected false")
	}
}