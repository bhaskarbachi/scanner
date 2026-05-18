package timing

import (
	"scanner/schemas"
	"scanner/utils"
)

type goodContext struct {
	inWeek                bool
	sym                   string
	weekly_3_6_9_macd     []float64
	weekly_3_6_9_signal   []float64
	weekly_12_26_9_macd   []float64
	weekly_12_26_9_signal []float64
	weeklyDataLen         int
	long                  bool
}

func GoodContextNOTimingAllBOTimings(inWeek bool, dailyData, weeklyData schemas.AllSymData, dailyIndicators, weeklyIndicators schemas.AllIndicatorsData) ([]string, []string) {

	var longList, shortList []string
	for sym, weeklySingleSymData := range weeklyData {

		reqData := goodContext{
			inWeek:                inWeek,
			sym:                   sym,
			weekly_3_6_9_macd:     weeklyIndicators.Macd_3_6_9.Macd[sym],
			weekly_3_6_9_signal:   weeklyIndicators.Macd_3_6_9.Signal[sym],
			weekly_12_26_9_macd:   weeklyIndicators.Macd_12_26_9.Macd[sym],
			weekly_12_26_9_signal: weeklyIndicators.Macd_12_26_9.Signal[sym],
			weeklyDataLen:         len(weeklySingleSymData),
		}

		//long context
		reqData.long = true
		if reqData.isReqContext() {
			longList = append(longList, sym)
		}

		//short context
		reqData.long = false
		if reqData.isReqContext() {
			shortList = append(shortList, sym)
		}

	}

	//bo timing lists
	longBOTiming, shortBOTiming := AllBOTimings(inWeek, dailyData, weeklyData, dailyIndicators, weeklyIndicators)

	//filter: our context sym should bot present in boTimings
	finalLongList := utils.ExcludingCommonElements(longList, longBOTiming)
	finalShortList := utils.ExcludingCommonElements(shortList, shortBOTiming)

	return finalLongList, finalShortList
}

// is this symbol has req context
func (g *goodContext) isReqContext() bool {
	return g.isTTContext() || g.isMMContext() || g.is12_26_9mom_3_6_9trend()
}

// does single sym has signal t-t in 3-6-9 and 12-26-9 cycles
func (g *goodContext) isTTContext() bool {
	var recentBar int
	if g.inWeek {
		recentBar = g.weeklyDataLen - 2
	} else {
		recentBar = g.weeklyDataLen - 1
	}

	var trend_3_6_9, trend_12_26_9 bool
	//3-6-9 signal trend
	if g.long {
		trend_3_6_9 = g.weekly_3_6_9_signal[recentBar] > 0
		trend_12_26_9 = g.weekly_12_26_9_signal[recentBar] > 0
	} else {
		trend_3_6_9 = g.weekly_3_6_9_signal[recentBar] < 0
		trend_12_26_9 = g.weekly_12_26_9_signal[recentBar] < 0
	}

	return trend_3_6_9 && trend_12_26_9
}

// does single sym has mom-mom in 3-6-9 and 12-26-9 cycles
func (g *goodContext) isMMContext() bool {
	var recentBar int
	if g.inWeek {
		recentBar = g.weeklyDataLen - 2
	} else {
		recentBar = g.weeklyDataLen - 1
	}

	var mom_3_6_9, mom_12_26_9 bool
	//3-6-9 signal trend
	if g.long {
		mom_3_6_9 = g.weekly_3_6_9_macd[recentBar] > g.weekly_3_6_9_signal[recentBar]
		mom_12_26_9 = g.weekly_12_26_9_macd[recentBar] > g.weekly_12_26_9_signal[recentBar]
	} else {
		mom_3_6_9 = g.weekly_3_6_9_macd[recentBar] < g.weekly_3_6_9_signal[recentBar]
		mom_12_26_9 = g.weekly_12_26_9_macd[recentBar] < g.weekly_12_26_9_signal[recentBar]
	}

	return mom_3_6_9 && mom_12_26_9
}

// does single sym has 12-26-9 mom and 3-6-9 signaltrend
func (g *goodContext) is12_26_9mom_3_6_9trend() bool {
	var recentBar int
	if g.inWeek {
		recentBar = g.weeklyDataLen - 2
	} else {
		recentBar = g.weeklyDataLen - 1
	}

	var trend_3_6_9, mom_12_26_9 bool
	//3-6-9 signal trend
	if g.long {
		trend_3_6_9 = g.weekly_3_6_9_signal[recentBar] > 0
		mom_12_26_9 = g.weekly_12_26_9_macd[recentBar] > g.weekly_12_26_9_signal[recentBar]
	} else {
		trend_3_6_9 = g.weekly_3_6_9_signal[recentBar] < 0
		mom_12_26_9 = g.weekly_12_26_9_macd[recentBar] < g.weekly_12_26_9_signal[recentBar]
	}

	return trend_3_6_9 && mom_12_26_9
}
