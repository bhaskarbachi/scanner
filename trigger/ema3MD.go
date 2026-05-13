package trigger

import (
	"scanner/schemas"
)

// 3 ema bend: with no pattern resistance
// open above 3 ema and close below 3 ema + 3 ema < 3 ema-previous
// 3 ema bend in previous bar + next bar fav side of 3 ema:
// same code but everything one bar back + c >3 ema and h < h1
func Ema3BendMD(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData) ([]string, []string) {
	//initialize result
	long_list := []string{}
	short_list := []string{}

	for sym, singleSymData := range dailyData {
		if sym != "TITAGARH" {
			continue
		}
		dataLen := len(singleSymData)
		signal_3_6_9 := dailyIndicators.Macd_3_6_9.Signal[sym]
		ema3 := dailyIndicators.Ema_3[sym]

		currentClose := singleSymData[dataLen-1].Close
		currentEma3 := ema3[dataLen-1]

		var upTrend bool
		if signal_3_6_9[dataLen-1] > 0 {
			upTrend = true
		} else if signal_3_6_9[dataLen-1] < 0 {
			upTrend = false
		} else {
			continue
		}

		//recent 3 ema bend
		variation1 := isItEma3Bend(singleSymData, ema3, dataLen-1, upTrend)
		//recent 3 ema bend in previous bar + next bar favoring close above 3 ema
		var variation2 bool
		if upTrend {
			variation2 = isItEma3Bend(singleSymData, ema3, dataLen-2, upTrend) && currentClose > currentEma3
		} else {
			variation2 = isItEma3Bend(singleSymData, ema3, dataLen-2, upTrend) && currentClose < currentEma3
		}

		hasPatt := variation1 || variation2

		//if we don't have pattern
		if !hasPatt {
			continue
		}

		// if we don't have structral reaction
		if !isStructralReaction(singleSymData, upTrend, dataLen-1) {
			continue
		}

		if upTrend {
			long_list = append(long_list, sym)
		} else {
			short_list = append(short_list, sym)
		}
	}
	return long_list, short_list
}

// -----------------------------------------helper functions------------------------------------
func isItEma3Bend(singleSymData schemas.SingleSymData, ema3 []float64, index int, upTrend bool) bool {
	currentOpen := singleSymData[index].Open
	currentClose := singleSymData[index].Close
	currentEma3 := ema3[index]
	previousEma3 := ema3[index-1]

	if upTrend {
		return currentOpen > currentEma3 && currentClose < currentEma3 && currentEma3 < previousEma3
	} else {
		return currentOpen < currentEma3 && currentClose > currentEma3 && currentEma3 > previousEma3
	}
}
