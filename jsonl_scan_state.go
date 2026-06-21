package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// jsonlScanState tracks per-file byte offset and cumulative usage for fast Claude/codeg polls.
type jsonlScanState struct {
	mu   sync.Mutex
	path string
	by   map[string]jsonlFileState
}

type jsonlFileState struct {
	Offset int64 `json:"offset"`
	Input  int64 `json:"input"`
	Output int64 `json:"output"`
	Events int64 `json:"events"`
}

func openJSONLScanState(root string) *jsonlScanState {
	s := &jsonlScanState{
		path: filepath.Join(root, "data", "jsonl_scan_state.json"),
		by:   map[string]jsonlFileState{},
	}
	_ = s.load()
	return s
}

func (s *jsonlScanState) load() error {
	if s == nil || s.path == "" {
		return nil
	}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	var m map[string]jsonlFileState
	if json.Unmarshal(raw, &m) == nil && m != nil {
		s.by = m
	}
	return nil
}

func (s *jsonlScanState) save() {
	if s == nil || s.path == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _ := json.MarshalIndent(s.by, "", "  ")
	_ = os.MkdirAll(filepath.Dir(s.path), 0755)
	_ = os.WriteFile(s.path, b, 0644)
}

func (s *jsonlScanState) scanFile(path string) (input, output int64, events int) {
	if s == nil {
		return scanJSONLUsageFull(path)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.by[path]
	f, err := os.Open(path)
	if err != nil {
		return st.Input, st.Output, int(st.Events)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return st.Input, st.Output, int(st.Events)
	}
	size := info.Size()
	if size < st.Offset {
		st.Offset = 0
		st.Input, st.Output, st.Events = 0, 0, 0
	}
	if _, err := f.Seek(st.Offset, 0); err != nil {
		return st.Input, st.Output, int(st.Events)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 256*1024), 8*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		var o map[string]any
		if json.Unmarshal(line, &o) != nil {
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
		st.Events++
		st.Input += jsonlUsageInput(u)
		st.Output += jsonlUsageOutput(u)
	}
	newOff, _ := f.Seek(0, 1)
	st.Offset = newOff
	s.by[path] = st
	if !ok || newOff != size {
		go s.save()
	}
	return st.Input, st.Output, int(st.Events)
}

func jsonlUsageInput(u map[string]any) int64 {
	var n int64
	n += int64(asFloat(u["input_tokens"]) + asFloat(u["prompt_tokens"]))
	n += int64(asFloat(u["cache_read_input_tokens"]) + asFloat(u["cache_creation_input_tokens"]))
	return n
}

func jsonlUsageOutput(u map[string]any) int64 {
	return int64(asFloat(u["output_tokens"]) + asFloat(u["completion_tokens"]))
}

func scanJSONLUsageFull(path string) (input, output int64, events int) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 256*1024), 8*1024*1024)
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
		input += jsonlUsageInput(u)
		output += jsonlUsageOutput(u)
	}
	return input, output, events
}

func scanJSONLUsage(path string) (input, output int64, events int) {
	if globalJSONLScan != nil {
		return globalJSONLScan.scanFile(path)
	}
	return scanJSONLUsageFull(path)
}

var globalJSONLScan *jsonlScanState