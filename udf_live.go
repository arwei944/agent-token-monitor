package main

// udfPatchLiveCandles merges the latest display (session) totals into the current bucket for realtime chart.
func udfPatchLiveCandles(state *MonitorState, agentID string, intervalSec int, mode string, candles []Candle, toUnix int64) []Candle {
	if state == nil || mode == "rate" || mode == "vol" {
		return candles
	}
	disp := state.getDisplaySummary()
	var total int64
	var running bool
	for _, a := range disp.Agents {
		if a.AgentID == agentID {
			total = a.TotalTokens
			running = a.Running
			break
		}
	}
	if total <= 0 && !running {
		return candles
	}
	bucket := toUnix/int64(intervalSec) * int64(intervalSec)
	v := float64(total)
	if v <= 0 && len(candles) > 0 {
		return candles
	}
	if len(candles) == 0 {
		return []Candle{{T: bucket, Open: v, High: v, Low: v, Close: v, Volume: 0}}
	}
	last := &candles[len(candles)-1]
	if last.T == bucket {
		last.Close = v
		if v > last.High {
			last.High = v
		}
		if v < last.Low || last.Low == 0 {
			last.Low = v
		}
		if v > 0 && last.Low > v {
			last.Low = v
		}
		return candles
	}
	if bucket > last.T {
		open := last.Close
		candles = append(candles, Candle{
			T: bucket, Open: open, High: v, Low: open, Close: v, Volume: 0,
		})
	}
	return candles
}