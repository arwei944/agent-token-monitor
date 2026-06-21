package main

import (
	"testing"
	"time"
)

func TestBjtDayKey0630(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Shanghai")
	// 2026-06-21 10:00 BJT -> anchor same day 06:30
	now := time.Date(2026, 6, 21, 10, 0, 0, 0, loc)
	day, anchor := bjtDayKey0630(now)
	if day != "2026-06-21" {
		t.Fatalf("day %s", day)
	}
	if anchor.Hour() != 6 || anchor.Minute() != 30 {
		t.Fatalf("anchor %v", anchor)
	}
	// before 06:30 -> yesterday
	early := time.Date(2026, 6, 21, 5, 0, 0, 0, loc)
	day2, _ := bjtDayKey0630(early)
	if day2 != "2026-06-20" {
		t.Fatalf("early day %s", day2)
	}
}