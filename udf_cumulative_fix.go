package main

import "math"

// udfFixCumulativeCandles removes erroneous zero dips on cumulative token OHLC (session totals).
func udfFixCumulativeCandles(candles []Candle, sessionTotal int64) []Candle {
	if len(candles) == 0 {
		return candles
	}
	live := float64(sessionTotal)
	for len(candles) > 1 {
		last := candles[len(candles)-1]
		if last.Close > 0 {
			break
		}
		candles = candles[:len(candles)-1]
	}
	for i := range candles {
		c := &candles[i]
		if math.IsNaN(c.Open) || math.IsNaN(c.High) || math.IsNaN(c.Low) || math.IsNaN(c.Close) {
			c.Open, c.High, c.Low, c.Close = 0, 0, 0, 0
		}
	}
	for i := 1; i < len(candles); i++ {
		prev := candles[i-1].Close
		cur := &candles[i]
		if prev <= 0 {
			continue
		}
		// Duplicate Hermes state-snapshots DB summed once → ~2× step on cumulative close.
		if cur.Close >= prev*1.85 && cur.Close <= prev*2.15 && (cur.Close-prev) >= prev*0.85 && (cur.Close-prev) <= prev*1.15 {
			inc := cur.Volume
			if inc <= 0 {
				inc = int64(cur.Close - prev)
			}
			if inc > int64(prev) {
				inc = int64(prev)
			}
			cur.Close = prev + float64(inc)
			if cur.High > cur.Close {
				cur.High = cur.Close
			}
			if cur.Open > cur.Close {
				cur.Open = prev
			}
			if cur.Low < prev {
				cur.Low = prev
			}
			continue
		}
		if cur.Close <= 0 || cur.Close < prev*0.01 {
			cur.Close = prev
		}
		if cur.Open <= 0 {
			cur.Open = prev
		}
		if cur.High < cur.Close {
			cur.High = cur.Close
		}
		if cur.Low <= 0 || cur.Low < prev {
			cur.Low = cur.Open
			if cur.Low < prev {
				cur.Low = prev
			}
			if cur.Low > cur.Close {
				cur.Low = cur.Close
			}
		}
	}
	if len(candles) > 0 && live > 0 {
		last := &candles[len(candles)-1]
		if last.Close <= 0 || last.Close < live*0.5 {
			if last.Open <= 0 && len(candles) > 1 {
				last.Open = candles[len(candles)-2].Close
			}
			last.Close = live
			if last.High < live {
				last.High = live
			}
			if last.Low <= 0 {
				if last.Open > 0 {
					last.Low = last.Open
				} else {
					last.Low = live
				}
			}
		}
	}
	return candles
}

func udfDisplaySessionTotal(state *MonitorState, agentID string) int64 {
	if state == nil {
		return 0
	}
	for _, a := range state.getDisplaySummary().Agents {
		if a.AgentID == agentID {
			return a.TotalTokens
		}
	}
	return 0
}