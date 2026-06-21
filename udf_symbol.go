package main

import "strings"

const udfRateSuffix = "~RATE"
const udfVolSuffix = "~VOL"

// udfParseFullSymbol parses AGENTS:id, AGENTS:id~RATE, AGENTS:id~VOL.
func udfParseFullSymbol(full string) (agent CanonicalAgent, mode string, ok bool) {
	mode = "total"
	full = strings.TrimSpace(full)
	stripSuffix := func(s string) (string, string) {
		if strings.HasSuffix(s, udfVolSuffix) {
			return strings.TrimSuffix(s, udfVolSuffix), "vol"
		}
		if strings.HasSuffix(s, udfRateSuffix) {
			return strings.TrimSuffix(s, udfRateSuffix), "rate"
		}
		return s, "total"
	}
	if !strings.HasPrefix(strings.ToUpper(full), "AGENTS:") {
		id, m := stripSuffix(strings.TrimSpace(full))
		agent, ok = canonicalByID(id)
		return agent, m, ok
	}
	rest := full[len("AGENTS:"):]
	rest, mode = stripSuffix(rest)
	agent, ok = canonicalByID(strings.TrimSpace(rest))
	return agent, mode, ok
}

func udfFullName(agentID string, mode string) string {
	switch mode {
	case "rate":
		return "AGENTS:" + agentID + udfRateSuffix
	case "vol":
		return "AGENTS:" + agentID + udfVolSuffix
	default:
		return "AGENTS:" + agentID
	}
}

func udfPeriodRateK(volume int64, intervalSec int) float64 {
	mins := float64(intervalSec) / 60.0
	if mins < 1e-9 {
		mins = 1
	}
	return float64(volume) / mins / 1000.0
}

func udfVolK(volume int64) float64 {
	return float64(volume) / 1000.0
}

func udfMainOHLC(bar Candle, mode string, intervalSec int) (o, h, l, c float64) {
	switch mode {
	case "rate":
		rk := udfPeriodRateK(bar.Volume, intervalSec)
		return rk, rk, rk, rk
	case "vol":
		vk := udfVolK(bar.Volume)
		return vk, vk, vk, vk
	default:
		return udfToM(bar.Open), udfToM(bar.High), udfToM(bar.Low), udfToM(bar.Close)
	}
}