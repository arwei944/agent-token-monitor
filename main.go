package main

import (
	"flag"
	"log"
	"path/filepath"
	"time"
)

func main() {
	addr := flag.String("addr", ":8092", "HTTP listen address")
	interval := flag.Duration("interval", 5*time.Second, "background collect interval")
	flag.Parse()

	root, _ := filepath.Abs(".")
	staticDir := filepath.Join(root, "static")

	snap, err := openSnapshotStore(root)
	if err != nil {
		log.Printf("snapshot store disabled: %v", err)
	}
	bl, _ := openBaseline(root)

	state := &MonitorState{versions: loadVersions(filepath.Join(root, "versions.json")), snapshots: snap, baseline: bl}
	if len(state.versions) == 0 {
		state.versions = defaultVersions(root)
	}

	var sessionBoot bool
	refresh := func() {
		trace := time.Now().UTC().Format("20060102T150405")
		s := composeCollect(trace)
		state.setSummary(s)
		if !sessionBoot {
			sessionBoot = true
			if state.baseline != nil {
				if err := state.baseline.ResetFromSummary(s, state.snapshots); err != nil {
					log.Printf("baseline reset: %v", err)
				}
			}
		}
		if state.snapshots != nil {
			if err := state.snapshots.RecordSummary(s); err != nil {
				log.Printf("snapshot record: %v", err)
			}
		}
	}
	refresh()
	go func() {
		t := time.NewTicker(*interval)
		defer t.Stop()
		for range t.C {
			refresh()
		}
	}()

	log.Printf("agent-token-monitor listening on http://127.0.0.1%s", *addr)
	if err := startHTTPServer(state, *addr, staticDir); err != nil {
		log.Fatal(err)
	}
}