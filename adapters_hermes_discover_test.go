package main

import (
	"testing"
)

func TestHermesStateDBRelAllowed(t *testing.T) {
	if !hermesStateDBRelAllowed(`state.db`) {
		t.Fatal("root state.db should be allowed")
	}
	if !hermesStateDBRelAllowed(`profiles\work\state.db`) {
		t.Fatal("profile state.db should be allowed")
	}
	if hermesStateDBRelAllowed(`state-snapshots\20260621-pre\state.db`) {
		t.Fatal("state-snapshots backup must be skipped")
	}
}