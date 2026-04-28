package scan

import (
	"scanner/schemas"
	"scanner/timing"
	"scanner/trigger"
	"scanner/utils"
	"slices"
)

type reqData struct {
	inWeek         bool
	sym            string
	singleSymData  schemas.SingleSymData
	macd_3_6_9     []float64
	signal_3_6_9   []float64
	macd_12_26_9   []float64
	signal_12_26_9 []float64
	upTrend        bool
	scanNumber     int
}

// weekly context scan
// scanNumber:: 1 : 3-6-9, 12-26-9 signal trend (can have mom)
// scanNumber:: 2 : 3-6-9, 12-26-9 mom only (no trend for both)
// scanNumber:: 3 : 3-6-9, 12-26-9 one has mom and other has trend (mom one has no trend and trend has no mom)
func Timing_scan(inWeek bool, dailyData, weeklyData schemas.AllSymData, dailyIndicators, weeklyIndicators schemas.AllIndicatorsData, scanNumber int) ([]string, []string) {
	//initialize return lists
	long_list := []string{}
	short_list := []string{}

	//all bo timings
	longTiming, shortTiming := timing.AllBOTimings(inWeek, dailyData, weeklyData, dailyIndicators, weeklyIndicators)
	//triggers(md)
	longTrigger, shortTrigger := trigger.AllTriggers(dailyData, dailyIndicators)

	for sym, singleSymData := range weeklyData {

		macd_3_6_9 := weeklyIndicators.Macd_3_6_9.Macd[sym]
		signal_3_6_9 := weeklyIndicators.Macd_3_6_9.Signal[sym]
		macd_12_26_9 := weeklyIndicators.Macd_12_26_9.Macd[sym]
		signal_12_26_9 := weeklyIndicators.Macd_12_26_9.Signal[sym]

		reqdata := reqData{
			inWeek:         inWeek,
			sym:            sym,
			singleSymData:  singleSymData,
			macd_3_6_9:     macd_3_6_9,
			signal_3_6_9:   signal_3_6_9,
			macd_12_26_9:   macd_12_26_9,
			signal_12_26_9: signal_12_26_9,
			scanNumber:     scanNumber,
		}

		//up trend
		//any timing present in above three lists
		hasLongTiming := slices.Index(longTiming, sym) != -1
		hasLongTrigger := slices.Index(longTrigger, sym) != -1
		if hasLongTiming && hasLongTrigger {
			reqdata.upTrend = true
			if reqdata.isReqContext() {
				long_list = append(long_list, sym)
			}
		}

		//down trend
		hasShortTiming := slices.Index(shortTiming, sym) != -1
		hasShortTrigger := slices.Index(shortTrigger, sym) != -1
		if hasShortTiming && hasShortTrigger {
			reqdata.upTrend = false
			if reqdata.isReqContext() {
				short_list = append(short_list, sym)
			}
		}
	}

	//export list to csv
	fileName := ""
	switch scanNumber {
	case 1:
		fileName = "both_trends"
	case 2:
		fileName = "both_moms"
	case 3:
		fileName = "one_trend_one_mom"
	}
	utils.WriteSymbolsToTLS(long_list, fileName+"_l", "timing")
	utils.WriteSymbolsToTLS(short_list, fileName+"_s", "timing")

	return long_list, short_list
}

// context 1 : 3-6-9, 12-26-9 signal trend (can have mom)
// context 2 : 3-6-9, 12-26-9 mom only (no trend for both)
// context 3 : 3-6-9, 12-26-9 one has mom and other has trend (mom one has no trend and trend has no mom)
func (r *reqData) isReqContext() bool {

	var realIndex int
	if r.inWeek {
		realIndex = len(r.singleSymData) - 2
	} else {
		realIndex = len(r.singleSymData) - 1
	}

	//trends and moms
	upTrend := r.upTrend
	trend_3_6_9 := trend(upTrend, r.signal_3_6_9, realIndex)
	trend_12_26_9 := trend(upTrend, r.signal_12_26_9, realIndex)
	mom_3_6_9 := mom(upTrend, r.macd_3_6_9, r.signal_3_6_9, realIndex)
	mom_12_26_9 := mom(upTrend, r.macd_12_26_9, r.signal_12_26_9, realIndex)

	//context 1 : 3-6-9, 12-26-9 signal trend(can have mom)
	if r.scanNumber == 1 && trend_3_6_9 && trend_12_26_9 {
		return true
	}

	//conext 2: 3-6-9, 12-26-9 mom only (no trend for both)
	if r.scanNumber == 2 && (mom_3_6_9 && mom_12_26_9) && (!trend_3_6_9 && !trend_12_26_9) {
		return true
	}

	// context 3 : 3-6-9, 12-26-9 one has mom and other has trend (mom one has no trend and trend has no mom)
	variation1 := trend_3_6_9 && mom_12_26_9 && !trend_12_26_9
	variation2 := trend_12_26_9 && mom_3_6_9 && !trend_3_6_9
	if r.scanNumber == 3 && (variation1 || variation2) {
		return true
	}

	return false
}
