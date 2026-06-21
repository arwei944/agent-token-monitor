package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

const traeLogScanAlgoVersion = "2"

type traeLogScanState struct {
	mu   sync.Mutex
	path string
	by   map[string]jsonlFileState
}

var globalTraeLogScan *traeLogScanState

func openTraeLogScanState(root string) *traeLogScanState {
	s := &traeLogScanState{
		path: filepath.Join(root, "data", "trae_log_scan_state.json"),
		by:   map[string]jsonlFileState{},
	}
	_ = s.load()
	s.ensureAlgoVersion()
	return s
}

func (s *traeLogScanState) ensureAlgoVersion() {
	if s == nil {
		return
	}
	meta := filepath.Join(filepath.Dir(s.path), "trae_log_scan_algo_version.txt")
	raw, _ := os.ReadFile(meta)
	if string(bytesTrimSpace(raw)) == traeLogScanAlgoVersion {
		return
	}
	s.mu.Lock()
	s.by = map[string]jsonlFileState{}
	s.mu.Unlock()
	_ = os.MkdirAll(filepath.Dir(meta), 0755)
	_ = os.WriteFile(meta, []byte(traeLogScanAlgoVersion), 0644)
	_ = os.Remove(s.path)
}

func bytesTrimSpace(b []byte) []byte {
	return bytesTrimSpaceImpl(b)
}

func bytesTrimSpaceImpl(b []byte) []byte {
	i, j := 0, len(b)
	for i < j && (b[i] == ' ' || b[i] == '\n' || b[i] == '\r' || b[i] == '	') {
		i++
	}
	for j > i && (b[j-1] == ' ' || b[j-1] == '\n' || b[j-1] == '\r' || b[j-1] == '	') {
		j--
	}
	return b[i:j]
}

func (s *traeLogScanState) load() error {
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

func (s *traeLogScanState) save() {
	if s == nil || s.path == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _ := json.MarshalIndent(s.by, "", "  ")
	_ = os.MkdirAll(filepath.Dir(s.path), 0755)
	_ = os.WriteFile(s.path, b, 0644)
}

func (s *traeLogScanState) scanFile(path string) (input, output int64, events int64) {
	if s == nil {
		return scanTraeAgentLog(path)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.by[path]
	f, err := os.Open(path)
	if err != nil {
		return st.Input, st.Output, st.Events
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return st.Input, st.Output, st.Events
	}
	size := info.Size()
	if size < st.Offset {
		st.Offset = 0
		st.Input, st.Output, st.Events = 0, 0, 0
	}
	if _, err := f.Seek(st.Offset, 0); err != nil {
		return st.Input, st.Output, st.Events
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 256*1024), 8*1024*1024)
	for sc.Scan() {
		in, out, ev := parseTraeLogLine(sc.Bytes())
		st.Input += in
		st.Output += out
		st.Events += ev
	}
	newOff, _ := f.Seek(0, 1)
	st.Offset = newOff
	s.by[path] = st
	if !ok || newOff != size {
		go s.save()
	}
	return st.Input, st.Output, st.Events
}

func parseTraeLogLine(line []byte) (input, output, events int64) {
	if m := reTraeTokenCount.FindSubmatch(line); len(m) == 2 {
		n := parseIntBytes(m[1])
		input += n
		events++
	}
	if m := reTraeTokenJSON.FindSubmatch(line); len(m) == 2 {
		n := parseIntBytes(m[1])
		input += n
		events++
	}
	if m := reTraeTokenJSON2.FindSubmatch(line); len(m) == 2 {
		n := parseIntBytes(m[1])
		input += n
		events++
	}
	lin, lout, lev := parseTraeSoloLiteLLMLine(line)
	input += lin
	output += lout
	events += lev
	pIn, pOut := scanRegexUsage(line)
	if pIn+pOut > 0 {
		input += pIn
		output += pOut
		events++
	}
	return input, output, events
}

func scanTraeAgentLog(path string) (input, output int64, events int64) {
	if globalTraeLogScan != nil {
		return globalTraeLogScan.scanFile(path)
	}
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 256*1024), 8*1024*1024)
	for sc.Scan() {
		in, out, ev := parseTraeLogLine(sc.Bytes())
		input += in
		output += out
		events += ev
	}
	return input, output, events
}