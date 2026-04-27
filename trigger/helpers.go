package trigger

import "scanner/schemas"

// is price touching ema 3
func no3emaDiv(currEma3 float64, currentHigh float64, currentLow float64) bool {
	return currentHigh >= currEma3 && currentLow <= currEma3
}

// checks if given index bar is structral reaction or not
func isStructralReaction(singleSymData schemas.SingleSymData, upTrend bool, index int) bool {
	if upTrend {
		return singleSymData[index].High < singleSymData[index-1].High
	} else {
		return singleSymData[index].Low > singleSymData[index-1].Low
	}
}
