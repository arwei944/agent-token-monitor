package main

// patchKlineFromLiveSummary updates the last candle and LastTotal from the latest polled summary.
func patchKlineFromLiveSummary(ak *AgentKline, u AgentUsage, intervalSec int) {
	if ak == nil {
		return
	}
	ak.LastTotal = u.TotalTokens
	if len(ak.Candles) == 0 {
		if u.TotalTokens <= 0 {
			return
		}
		v := float64(u.TotalTokens)
		ak.Candles = []Candle{{T: 0, Open: v, High: v, Low: v, Close: v, Volume: 0}}
		return
	}
	last := &ak.Candles[len(ak.Candles)-1]
	v := float64(u.TotalTokens)
	prevClose := last.Close
	if v <= 0 && prevClose > 0 {
		v = prevClose
	}
	last.Close = v
	if v > last.High {
		last.High = v
	}
	if v > 0 {
		if last.Open <= 0 {
			last.Open = v
		}
		if last.Low <= 0 || last.Low > v {
			last.Low = last.Open
			if last.Low <= 0 || last.Low > v {
				last.Low = v
			}
		}
	}
	ak.Candles = udfFixCumulativeCandles(ak.Candles, u.TotalTokens)
	ak.RatePerMin = candleRatePerMin(ak.Candles, intervalSec)
}