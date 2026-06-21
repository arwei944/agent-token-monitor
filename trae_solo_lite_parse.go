package main

import (
	"bytes"
	"encoding/json"
	"strings"
)

var reTraeTimingCostPrefix = []byte(`TimingCostOriginEvent { data: "`)

func parseTraeSoloLiteLLMLine(line []byte) (input, output int64, events int64) {
	raw, ok := extractTraeTimingCostJSON(line)
	if !ok {
		return 0, 0, 0
	}
	var o struct {
		Name                 string  `json:"name"`
		ServerProcessingTime float64 `json:"server_processing_time"`
		InputTokens          float64 `json:"input_tokens"`
		OutputTokens         float64 `json:"output_tokens"`
		TotalTokens          float64 `json:"total_tokens"`
	}
	if json.Unmarshal(raw, &o) != nil || o.Name != "llm_raw_chat_v2" {
		return 0, 0, 0
	}
	events = 1
	if o.TotalTokens > 0 {
		input += int64(o.TotalTokens)
		return input, 0, events
	}
	if o.InputTokens > 0 || o.OutputTokens > 0 {
		input += int64(o.InputTokens)
		output += int64(o.OutputTokens)
		return input, output, events
	}
	if o.ServerProcessingTime > 0 {
		input += int64(o.ServerProcessingTime)
	}
	return input, output, events
}

func extractTraeTimingCostJSON(line []byte) ([]byte, bool) {
	i := bytes.Index(line, reTraeTimingCostPrefix)
	if i < 0 {
		return nil, false
	}
	rest := line[i+len(reTraeTimingCostPrefix):]
	end := bytes.Index(rest, []byte(`" }`))
	if end < 0 {
		return nil, false
	}
	s := strings.ReplaceAll(string(rest[:end]), `\"`, `"`)
	return []byte(s), true
}