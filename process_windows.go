package main

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var (
	tasklistCache     string
	tasklistCacheTime time.Time
	tasklistMu        sync.Mutex
)

func atomTasklistSnapshot() string {
	tasklistMu.Lock()
	defer tasklistMu.Unlock()
	if time.Since(tasklistCacheTime) < 8*time.Second && tasklistCache != "" {
		return tasklistCache
	}
	out, err := exec.Command("tasklist").Output()
	if err != nil {
		return tasklistCache
	}
	tasklistCache = strings.ToLower(string(out))
	tasklistCacheTime = time.Now()
	return tasklistCache
}

func atomProcessRunning(processNames []string) bool {
	snap := atomTasklistSnapshot()
	if snap == "" {
		return false
	}
	for _, n := range processNames {
		if n == "" {
			continue
		}
		if strings.Contains(snap, strings.ToLower(n)) {
			return true
		}
	}
	return false
}

func atomPathExists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}