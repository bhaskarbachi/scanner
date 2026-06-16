package trigger

import (
	"scanner/schemas"
)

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
		ema3 := dailyIndicators.Ema_3[sym]

		currentClose := singleSymData[dataLen-1].Close
		currentOpen := singleSymData[dataLen-1].Open
		currentEma6 := dailyIndicators.Ema_6[sym][dataLen-1]
		currentLow := singleSymData[dataLen-1].Low

		var upTrend bool
		if signal_3_6_9[dataLen-1] > 0 {
			upTrend = true
		} else if signal_3_6_9[dataLen-1] < 0 {
			upTrend = false
		} else {
			continue
		}

		//long
		if upTrend {
			// g-r-g
			g_r_g := isGreen(singleSymData, dataLen-3) && isRed(singleSymData, dataLen-2) && isGreen(singleSymData, dataLen-1)
			//g-r-r
			g_r_r := isGreen(singleSymData, dataLen-2) && isRed(singleSymData, dataLen-2) && isRed(singleSymData, dataLen-1)

			//g-r-r-g
			g_r_r_g := isGreen(singleSymData, dataLen-4) && isRed(singleSymData, dataLen-3) && isRed(singleSymData, dataLen-2) && isGreen(singleSymData, dataLen-1)
			//g_r_r_r
			g_r_r_r := isGreen(singleSymData, dataLen-4) && isRed(singleSymData, dataLen-3) && isRed(singleSymData, dataLen-2) && isRed(singleSymData, dataLen-1)

			colorPatt3 := (g_r_g || g_r_r) && (inNabrsNo3EmaDiv(ema3, singleSymData, 3, dataLen))
			colorPatt4 := (g_r_r_g || g_r_r_r) && (inNabrsNo3EmaDiv(ema3, singleSymData, 4, dataLen))

			// 6 ema test in recent bar
			type1 := currentClose > currentEma6 && currentLow <= currentEma6 && currentOpen >= currentEma6
			type2 := currentClose >= currentEma6 && currentLow <= currentEma6 && currentOpen > currentEma6
			test_6_ema := type1 || type2

			if (colorPatt3 || colorPatt4) && test_6_ema && isStructralReaction(singleSymData, upTrend, dataLen-1) {
				long_list = append(long_list, sym)
			}
		}

		//short
		if !upTrend {
			// r_g_r
			r_g_r := isRed(singleSymData, dataLen-3) && isGreen(singleSymData, dataLen-2) && isRed(singleSymData, dataLen-1)
			//r_g_g
			r_g_g := isRed(singleSymData, dataLen-2) && isGreen(singleSymData, dataLen-2) && isGreen(singleSymData, dataLen-1)

			//r_g_g_r
			r_g_g_r := isRed(singleSymData, dataLen-4) && isGreen(singleSymData, dataLen-3) && isGreen(singleSymData, dataLen-2) && isRed(singleSymData, dataLen-1)
			//r_g_g_g
			r_g_g_g := isRed(singleSymData, dataLen-4) && isGreen(singleSymData, dataLen-3) && isGreen(singleSymData, dataLen-2) && isGreen(singleSymData, dataLen-1)

			colorPatt3 := (r_g_r || r_g_g) && (inNabrsNo3EmaDiv(ema3, singleSymData, 3, dataLen))
			colorPatt4 := (r_g_g_r || r_g_g_g) && (inNabrsNo3EmaDiv(ema3, singleSymData, 4, dataLen))

			// 6 ema test in recent bar
			type1 := currentClose > currentEma6 && currentLow <= currentEma6 && currentOpen >= currentEma6
			type2 := currentClose >= currentEma6 && currentLow <= currentEma6 && currentOpen > currentEma6
			test_6_ema := type1 || type2

			if (colorPatt3 || colorPatt4) && test_6_ema && isStructralReaction(singleSymData, upTrend, dataLen-1) {
				short_list = append(short_list, sym)
			}
		}

	}

	return long_list, short_list
}

// is it green bar at given index
func isGreen(singleSymData schemas.SingleSymData, index int) bool {
	return singleSymData[index].Close > singleSymData[index].Open
}

// is it red bar at given index
func isRed(singleSymData schemas.SingleSymData, index int) bool {
	return singleSymData[index].Close < singleSymData[index].Open
}

// no 3 ema div in given number of bars (from last index)
func inNabrsNo3EmaDiv(ema3 []float64, singleSymData schemas.SingleSymData, nbars, dataLen int) bool {
	for i := dataLen - 1; i >= dataLen-nbars; i-- {
		if !no3emaDiv(ema3[i], singleSymData[i].High, singleSymData[i].Low) {
			return false
		}
	}
	return true
}
