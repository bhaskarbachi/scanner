package trigger

import (
	"scanner/schemas"
)

// adv trend + but atleast have mom in 3-6-9 cycle
// more proable: 3-6-9 macd trend
func AdvTrendFavMom(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData) ([]string, []string) {
	//initialize results
	var long_list, short_list []string

	for sym, singleSymData := range dailyData {
		dataLen := len(singleSymData)
		macd_3_6_9 := dailyIndicators.Macd_3_6_9.Macd[sym]
		signal_3_6_9 := dailyIndicators.Macd_3_6_9.Signal[sym]

		var upTrend bool
		//adv trend for long else it will scan for short
		if signal_3_6_9[dataLen-1] < 0 {
			upTrend = true
		} else if signal_3_6_9[dataLen-1] > 0 {
			upTrend = false
		} else {
			continue
		}

		// fav structral reaction
		if !isStructralReaction(singleSymData, upTrend, dataLen-1) {
			continue
		}

		//long and no 3-6-9 mom
		if upTrend && macd_3_6_9[dataLen-1] < signal_3_6_9[dataLen-1] {
			continue
		}
		//short and no 3-6-9 mom
		if !upTrend && macd_3_6_9[dataLen-1] > signal_3_6_9[dataLen-1] {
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

// func to find list of sym which are have adv structral reaction and failed favourably in adv trend
// return long and short list
func AdvTrendStructralReactionFailed(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData) ([]string, []string) {
	//initialize result
	long_list := []string{}
	short_list := []string{}

	for sym, singleSymData := range dailyData {

		dataLen := len(singleSymData)
		signal_3_6_9 := dailyIndicators.Macd_3_6_9.Signal[sym]

		var upTrend bool
		//adv trend for long else it will scan for short
		if signal_3_6_9[dataLen-1] < 0 {
			upTrend = true
		} else if signal_3_6_9[dataLen-1] > 0 {
			upTrend = false
		} else {
			continue
		}

		//  recent-1 bar is oppsite side structral reaction
		if !isStructralReaction(singleSymData, !upTrend, dataLen-2) {
			continue
		}

		// recent bar is failed to break structral reaction
		if !isFavFailedBOOfStructral(upTrend, dataLen-1, singleSymData) {
			continue
		}

		// recent bar is strutcral reaction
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

func AdvTrendFavStrucralReaction(daily_data schemas.AllSymData, daily_indicators schemas.AllIndicatorsData) ([]string, []string) {
	//init results
	long_list := []string{}
	short_list := []string{}

	for sym, singleSymData := range daily_data {
		dataLen := len(singleSymData)
		signal_3_6_9 := daily_indicators.Macd_3_6_9.Signal[sym]

		var upTrend bool
		//adv trend for long else it will scan for short
		if signal_3_6_9[dataLen-1] < 0 {
			upTrend = true
		} else if signal_3_6_9[dataLen-1] > 0 {
			upTrend = false
		} else {
			continue
		}

		// fav structral reaction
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

// ----------------------------------------helpers----------------------------------------------------

// func to find if above structral reaction is failed
func isFavFailedBOOfStructral(upTrend bool, index int, singleSymData schemas.SingleSymData) bool {

	var variation1, variation2 bool
	if upTrend {
		variation1 = singleSymData[index].Low <= singleSymData[index-1].Low &&
			singleSymData[index].Close > singleSymData[index-1].Low
		variation2 = singleSymData[index].Low <= singleSymData[index-1].Low &&
			singleSymData[index].Close == singleSymData[index-1].Low && singleSymData[index].Open > singleSymData[index-1].Low
	} else {
		variation1 = singleSymData[index].High >= singleSymData[index-1].High &&
			singleSymData[index].Close < singleSymData[index-1].High
		variation2 = singleSymData[index].High >= singleSymData[index-1].High &&
			singleSymData[index].Close == singleSymData[index-1].High && singleSymData[index].Open < singleSymData[index-1].High
	}

	return variation1 || variation2
}
