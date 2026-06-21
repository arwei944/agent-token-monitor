package main

import "time"

// udfSessionAnchor1655 returns the latest Asia/Shanghai 16:55:00 instant not after now.
// K-lines with bucket start T strictly before this are hidden from UDF history.
func udfSessionAnchor1655(now time.Time) int64 {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.UTC
	}
	t := now.In(loc)
	y, m, d := t.Date()
	anchor := time.Date(y, m, d, 16, 55, 0, 0, loc)
	if t.Before(anchor) {
		anchor = anchor.AddDate(0, 0, -1)
	}
	return anchor.Unix()
}

func udfBarAllowedAfter1655(barT int64, now time.Time) bool {
	return barT >= udfSessionAnchor1655(now)
}