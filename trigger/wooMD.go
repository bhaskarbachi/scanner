package trigger

import (
	"scanner/schemas"
)

// woo 3-6-9 md: two bar woo + g-r or r-g in last two bars, one bar woo + g/r-g or r/ in last two bars
// signalWoo: if it is true we look for signal ine other wise zero line woo
func WOO_3_6_9_md(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData, signalWoo bool) ([]string, []string) {

	//initialize result
	long_list := []string{}
	short_list := []string{}

	for sym, singleSymData := range dailyData {
		dataLen := len(singleSymData)

		//need 3-6-9 signal trend in last two bars
		macd := dailyIndicators.Macd_3_6_9.Macd[sym]
		signal := dailyIndicators.Macd_3_6_9.Signal[sym]

		// if it signal woo: signal_or_zero will be signal
		// else it is zero line
		var signal_or_zero []float64
		if signalWoo {
			signal_or_zero = signal
		} else {
			signal_or_zero = make([]float64, dataLen)
		}

		//find recent woo BO Index
		wooBOIndex, trend := findWooBOIndex(macd, signal, signal_or_zero, dataLen)

		//no woo (either long or short)
		// woo lenth more than two bars
		wooLen := dataLen - wooBOIndex
		if wooBOIndex == -1 || wooLen > 2 {
			continue
		}

		//trend
		var upTrend bool
		if trend == "up" {
			upTrend = true
		} else {
			upTrend = false
		}

		if !isWOOPattPresent(upTrend, singleSymData, dataLen, wooLen) {
			continue
		}

		//filter for signal woo: macd need to above zero for long and below for short
		if signalWoo {
			if upTrend {
				if macd[dataLen-1] <= 0 {
					continue
				}
			} else {
				if macd[dataLen-1] >= 0 {
					continue
				}
			}
		}

		//should have structral reaction
		if !isStructralReaction(singleSymData, upTrend, dataLen-1) {
			continue
		}

		//if above all pass add it list according trend
		if upTrend {
			long_list = append(long_list, sym)
		} else {
			short_list = append(short_list, sym)
		}

	}

	return long_list, short_list
}

// extend signal/zero woo: more than 2 bars signal woo
// signalWoo: if it is true we look for signal ine other wise zero line woo
// filter 1: after woo, any bar after first woo bar should not close above/below that bar for long/short respectively
// filter 2: recent bar should be close above woo bar low but low is below or equal to woo bar low for long,
// close below woo bar high but high is above or equal to woo bar high for short
func WOO_3_6_9_extended_md(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData, signalWoo bool) ([]string, []string) {
	//initialize result
	long_list := []string{}
	short_list := []string{}

	for sym, singleSymData := range dailyData {

		dataLen := len(singleSymData)
		macd := dailyIndicators.Macd_3_6_9.Macd[sym]
		signal := dailyIndicators.Macd_3_6_9.Signal[sym]

		// if it signal woo: signal_or_zero will be signal
		// else it is zero line
		var signal_or_zero []float64
		if signalWoo {
			signal_or_zero = signal
		} else {
			signal_or_zero = make([]float64, dataLen)
		}

		//find recent woo BO Index
		wooBOIndex, trend := findWooBOIndex(macd, signal, signal_or_zero, dataLen)

		// if no recent woo BO, continue
		// if recent woo BO is not greater than the last two bars, continue
		if wooBOIndex == -1 || dataLen-wooBOIndex <= 2 {
			continue
		}

		var upTrend bool
		//is is it up trend
		if trend == "up" {
			upTrend = true
		} else {
			upTrend = false
		}

		//filter 1: after woo, any bar after first woo bar should not close above/below that bar for long/short respectively
		if !noAdvCloseOfWooBar(singleSymData, dataLen, wooBOIndex, upTrend) {
			continue
		}

		// filter 2: recent bar should be close above woo bar low but low is below or equal to woo bar low for long,
		// close below woo bar high but high is above or equal to woo bar high for short
		if !favorableTouchOfWooBar(singleSymData, dataLen, wooBOIndex, upTrend) {
			continue
		}

		//should have structral reaction
		if !isStructralReaction(singleSymData, upTrend, dataLen-1) {
			continue
		}

		// if pass all filters, add to list
		if upTrend {
			long_list = append(long_list, sym)
		} else {
			short_list = append(short_list, sym)
		}
	}

	return long_list, short_list
}

// ----------------------------------------------------- helper functions ------------------------------------
// for two bar woo: two bar pattern(r-g for long, g-r for short)
// for one bar woo: one or bar two bar pattern(r-g/r for long, g-r/g for short)
func isWOOPattPresent(upTrend bool, singleSymData schemas.SingleSymData, dataLen int, wooLen int) bool {
	currentClose := singleSymData[dataLen-1].Close
	previousClose := singleSymData[dataLen-2].Close
	currentOpen := singleSymData[dataLen-1].Open
	previousOpen := singleSymData[dataLen-2].Open

	currHigh := singleSymData[dataLen-1].High
	currLow := singleSymData[dataLen-1].Low
	prevHigh := singleSymData[dataLen-2].High
	prevLow := singleSymData[dataLen-2].Low
	if upTrend {

		//color patterns
		r_g := previousClose < previousOpen && currentClose > currentOpen
		r := currentClose < currentOpen

		//pa rev
		pa_rev1 := currLow < prevLow && currentClose >= prevLow && currentOpen > prevLow
		pa_rev2 := currLow < prevLow && currentClose > prevLow && currentOpen >= prevLow
		pa_rev := pa_rev1 || pa_rev2

		if wooLen == 2 {
			return r_g || pa_rev
		} else {
			return r_g || r || pa_rev
		}
	} else {

		//color patterns
		g_r := previousClose > previousOpen && currentClose < currentOpen
		g := currentClose > currentOpen

		//pa rev
		pa_rev1 := currHigh > prevHigh && currentClose <= prevHigh && currentOpen < prevHigh
		pa_rev2 := currHigh > prevHigh && currentClose < prevHigh && currentOpen <= prevHigh
		pa_rev := pa_rev1 || pa_rev2

		if wooLen == 2 {
			return g_r || pa_rev
		} else {
			return g_r || g || pa_rev
		}
	}
}

// find the most recent crossover index
// for signal woo: signal_or_zero is signal data
// for zero line woo: signal_or_zero is zero line (array of zeros with same length as macd and signal)
// we return the index of crossover and the direction of crossover (true for bullish, false for bearish)
func findWooBOIndex(macd []float64, signal []float64, signal_or_zero []float64, dataLen int) (int, string) {
	if signal[dataLen-1] > 0 && macd[dataLen-1] < signal[dataLen-1] {
		for i := dataLen - 1; i > 0; i-- {
			//no signal trend
			if signal[i] <= 0 {
				break
			}
			if signal[i] > 0 && macd[i] < signal_or_zero[i] && macd[i-1] >= signal_or_zero[i-1] {
				return i, "up"
			}
		}
	} else if signal[dataLen-1] < 0 && macd[dataLen-1] > signal[dataLen-1] {
		for i := dataLen - 1; i > 0; i-- {
			//no signal trend
			if signal[i] >= 0 {
				break
			}
			if signal[i] < 0 && macd[i] > signal_or_zero[i] && macd[i-1] <= signal_or_zero[i-1] {
				return i, "down"
			}
		}
	}
	return -1, "" // return -1 if no crossover found
}

// no close above/below woo BO bar for long/short respectively
// close: current close price > woo BO bar for long, close < woo BO bar for short
func noAdvCloseOfWooBar(singleSymData schemas.SingleSymData, dataLen int, wooBOIndex int, upTrend bool) bool {
	if upTrend {
		for i := wooBOIndex + 1; i < dataLen; i++ {
			if singleSymData[i].Close < singleSymData[wooBOIndex].Low {
				return false
			}
		}
	} else {
		for i := wooBOIndex + 1; i < dataLen; i++ {
			if singleSymData[i].Close > singleSymData[wooBOIndex].High {
				return false
			}
		}
	}
	return true
}

// recent bar should be close above woo bar low but low is below or equal to woo bar low for long,
// close below woo bar high but high is above or equal to woo bar high for short
func favorableTouchOfWooBar(singleSymData schemas.SingleSymData, dataLen int, wooBOIndex int, upTrend bool) bool {
	if upTrend {
		closeVar1 := singleSymData[dataLen-1].Close > singleSymData[wooBOIndex].Low
		closeVar2 := singleSymData[dataLen-1].Close == singleSymData[wooBOIndex].Low &&
			singleSymData[dataLen-1].Open > singleSymData[wooBOIndex].Low

		return (closeVar1 || closeVar2) && singleSymData[dataLen-1].Low <= singleSymData[wooBOIndex].Low
	} else {
		closeVar1 := singleSymData[dataLen-1].Close < singleSymData[wooBOIndex].High

		closeVar2 := singleSymData[dataLen-1].Close == singleSymData[wooBOIndex].High &&
			singleSymData[dataLen-1].Open < singleSymData[wooBOIndex].High

		return (closeVar1 || closeVar2) && singleSymData[dataLen-1].High >= singleSymData[wooBOIndex].High
	}
}
