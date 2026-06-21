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