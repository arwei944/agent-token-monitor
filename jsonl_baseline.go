package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// sumJSONLUsageBefore sums usage events in Claude project JSONL with timestamp <= anchor (UTC).
func sumJSONLUsageBefore(projectsRoot string, pathFilter func(rel string) bool, anchorUTC time.Time) (input, output int64) {
	if projectsRoot == "" {
		return 0, 0
	}
	_ = filepath.WalkDir(projectsRoot, func(p string, d os.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".jsonl") {
			return nil
		}
		rel, _ := filepath.Rel(projectsRoot, p)
		if pathFilter != nil && !pathFilter(rel) {
			return nil
		}
		in, out := sumJSONLFileUsageBefore(p, anchorUTC)
		input += in
		output += out
		return nil
	})
	return input, output
}

func sumJSONLFileUsageBefore(path string, anchorUTC time.Time) (input, output int64) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 256*1024), 8*1024*1024)
	for sc.Scan() {
		var o map[string]any
		if json.Unmarshal(sc.Bytes(), &o) != nil {
			continue
		}
		ts := parseJSONLLineTime(o)
		if !ts.IsZero() && ts.After(anchorUTC) {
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
		input += jsonlUsageInput(u)
		output += jsonlUsageOutput(u)
	}
	return input, output
}

func parseJSONLLineTime(o map[string]any) time.Time {
	for _, key := range []string{"timestamp", "created_at", "time"} {
		if v, ok := o[key].(string); ok && v != "" {
			if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
				return t.UTC()
			}
			if t, err := time.Parse(time.RFC3339, v); err == nil {
				return t.UTC()
			}
		}
	}
	return time.Time{}
}