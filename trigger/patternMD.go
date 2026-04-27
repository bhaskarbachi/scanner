package trigger

import "scanner/schemas"

// pattern md: for long >> g-r-g, g-r-r, short >>  r-g-r, r-g-g
// no 3 ema div in three bars
// 6 ema test in recent bar
func PatternMD(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData) ([]string, []string) {
	//initialize result
	long_list := []string{}
	short_list := []string{}

	for sym, singleSymData := range dailyData {
		dataLen := len(singleSymData)
		signal_3_6_9 := dailyIndicators.Macd_3_6_9.Signal[sym]

		currentClose := singleSymData[dataLen-1].Close
		currentOpen := singleSymData[dataLen-1].Open
		previousClose := singleSymData[dataLen-2].Close
		previousOpen := singleSymData[dataLen-2].Open
		previousClose_2 := singleSymData[dataLen-3].Close
		previousOpen_2 := singleSymData[dataLen-3].Open

		currentEma6 := dailyIndicators.Ema_6[sym][dataLen-1]

		currentEma3 := dailyIndicators.Ema_3[sym][dataLen-1]
		previousEma3 := dailyIndicators.Ema_3[sym][dataLen-2]
		previousEma3_2 := dailyIndicators.Ema_3[sym][dataLen-3]

		currentHigh := singleSymData[dataLen-1].High
		previousHigh := singleSymData[dataLen-2].High
		previousHigh_2 := singleSymData[dataLen-3].High
		currentLow := singleSymData[dataLen-1].Low
		previousLow := singleSymData[dataLen-2].Low
		previousLow_2 := singleSymData[dataLen-3].Low

		var upTrend bool
		if signal_3_6_9[dataLen-1] > 0 {
			upTrend = true
		} else if signal_3_6_9[dataLen-1] < 0 {
			upTrend = false
		} else {
			continue
		}

		//long
		// g-r-g
		if upTrend && currentClose > currentOpen && previousClose < previousOpen && previousClose_2 > previousOpen_2 {
			// no 3 ema div in three bars
			cuurentBar := no3emaDiv(currentEma3, currentHigh, currentLow)
			previousBar := no3emaDiv(previousEma3, previousHigh, previousLow)
			previousBar2 := no3emaDiv(previousEma3_2, previousHigh_2, previousLow_2)
			no_3_ema_div := cuurentBar && previousBar && previousBar2

			// 6 ema test in recent bar
			type1 := currentClose > currentEma6 && currentLow <= currentEma6 && currentOpen >= currentEma6
			type2 := currentClose >= currentEma6 && currentLow <= currentEma6 && currentOpen > currentEma6
			test_6_ema := type1 || type2

			if no_3_ema_div && test_6_ema && isStructralReaction(singleSymData, upTrend, dataLen-1) {
				long_list = append(long_list, sym)
			}

		}

		//short
		// r-g-r
		if !upTrend && currentClose < currentOpen && previousClose > previousOpen && previousClose_2 < previousOpen_2 {
			// no 3 ema div in three bars
			cuurentBar := no3emaDiv(currentEma3, currentHigh, currentLow)
			previousBar := no3emaDiv(previousEma3, previousHigh, previousLow)
			previousBar2 := no3emaDiv(previousEma3_2, previousHigh_2, previousLow_2)
			no_3_ema_div := cuurentBar && previousBar && previousBar2

			// 6 ema test in recent bar
			type1 := currentClose < currentEma6 && currentHigh >= currentEma6 && currentOpen <= currentEma6
			type2 := currentClose <= currentEma6 && currentHigh >= currentEma6 && currentOpen < currentEma6
			test_6_ema := type1 || type2

			if no_3_ema_div && test_6_ema && isStructralReaction(singleSymData, upTrend, dataLen-1) {
				short_list = append(short_list, sym)
			}
		}
	}

	return long_list, short_list
}
