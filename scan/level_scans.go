package scan

import (
	"fmt"
	"scanner/levels"
	"scanner/schemas"
	"scanner/timing"
	"scanner/tl"
	"scanner/trigger"
	"scanner/utils"
	"slices"
)

type levelScanData struct {
	inWeek                            bool
	weeklyData, dailyData             schemas.AllSymData
	weeklyIndicators, dailyIndicators schemas.AllIndicatorsData
	longTiming, shortTiming           []string
	longGoodContext, shortGoodContext []string
	longTrigger, shortTrigger         []string
	longList, shortList               []string
	timingScan                        bool
}

// scan with timing from context and trigger(md) + with variable level(selected by user)
func Level_scans(inWeek bool, weeklyData, dailyData schemas.AllSymData, weeklyIndicators, dailyIndicators schemas.AllIndicatorsData, timingScan bool) {
	//all bo timings
	longTiming, shortTiming := timing.AllBOTimings(inWeek, dailyData, weeklyData, dailyIndicators, weeklyIndicators)
	//good context without bo timings
	longGoodContext, shortGoodContext := timing.GoodContextNOTimingAllBOTimings(inWeek, dailyData, weeklyData, dailyIndicators, weeklyIndicators)
	//triggers(md)
	longTrigger, shortTrigger := trigger.AllTriggers(dailyData, dailyIndicators)

	myLevelScanData := levelScanData{
		inWeek:           inWeek,
		weeklyData:       weeklyData,
		dailyData:        dailyData,
		weeklyIndicators: weeklyIndicators,
		dailyIndicators:  dailyIndicators,
		longTiming:       longTiming,
		shortTiming:      shortTiming,
		longGoodContext:  longGoodContext,
		shortGoodContext: shortGoodContext,
		longTrigger:      longTrigger,
		shortTrigger:     shortTrigger,
		timingScan:       timingScan,
	}

	//update long list and short list with symbols which have both timing(context) and trigger(md)
	myLevelScanData.longList, myLevelScanData.shortList = myLevelScanData.isFinalTrigger()

	//scan types
	myLevelScanData.all_weekly_level_scan()

}

// should have both cycle timing and trigger(md)
func (l levelScanData) isFinalTrigger() ([]string, []string) {
	var longList, shortList []string
	for sym := range l.weeklyData {

		//contexts (long and short)
		var hasLongContext, hasShortContext bool
		if l.timingScan {
			hasLongContext = slices.Index(l.longTiming, sym) != -1
			hasShortContext = slices.Index(l.shortTiming, sym) != -1
		} else {
			hasLongContext = slices.Index(l.longGoodContext, sym) != -1
			hasShortContext = slices.Index(l.shortGoodContext, sym) != -1
		}

		//triggers (long and short)
		hasLongTrigger := slices.Index(l.longTrigger, sym) != -1
		hasShortTrigger := slices.Index(l.shortTrigger, sym) != -1

		//long list
		if hasLongContext && hasLongTrigger {
			longList = append(longList, sym)
		}

		//short list
		if hasShortContext && hasShortTrigger {
			shortList = append(shortList, sym)
		}
	}

	return longList, shortList
}

//--------------------------------------heleprs-----------------------------

// all in one level scan
func (l levelScanData) all_weekly_level_scan() {

	// types of levels: channel level , x level , y level, range(h/l) BO, range(h/l) adv test + bo of adv level
	finalLongList1, finalShortList1 := l.weekly_recentBO_levels_scan()

	//type of levels: pa rev level, pb level, first adv bo level
	finalLongList2, finalShortList2 := l.weekly_odd_level_scan()

	//types of levels: trend seq tl, counter trend seq tl
	finalLongList3, finalShortList3 := l.weekly_seq_tl_level_scan()

	//combine multiple lists and remove duplicates
	finalLongList := utils.UniqueStrings(finalLongList1, finalLongList2, finalLongList3)
	finalShortList := utils.UniqueStrings(finalShortList1, finalShortList2, finalShortList3)

	printLists(finalLongList, finalShortList)

	var scanName string
	if l.timingScan {
		scanName = "context_bo_timing_all_weekly_levels"
	} else {
		scanName = "good_context_without_bo_timing_all_weekly_levels"
	}
	exportToTLS(scanName, finalLongList, finalShortList)
	
	fmt.Println()
	fmt.Println("types of levels: x level, first y level, first channel bo level(channel level)")
	fmt.Println("range(h/l) BO, range(h/l) adv test + bo of adv level")
	fmt.Println("weekly bar 10/20/50 levels, weekly bar 10/20/50 x levels")
	fmt.Println("pa rev level, pb level, first adv bo level ")
	fmt.Println("trend seq tl, counter trend seq tl")
}

// types of levels: channel level , x level , y level, range(h/l) BO, range(h/l) adv test + bo of adv level
func (l levelScanData) weekly_recentBO_levels_scan() ([]string, []string) {
	//channel level
	finalLongList1 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList1 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)
	//x level
	finalLongList2 := levels.WXLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList2 := levels.WXLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)
	//first y level
	finalLongList3 := levels.WFirstYLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList3 := levels.WFirstYLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)

	//w range(h/l) BO level
	finalLongList4 := levels.WRangeBOLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList4 := levels.WRangeBOLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)

	//range(h/l) adv test + bo of adv level
	finalLongList5 := levels.WAdvLevelBOLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList5 := levels.WAdvLevelBOLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)

	//weekly bar 10/20/50 level scan
	finalLongList6, finalShortList6 := l.weekly_bar_10_20_50_level()

	//weekly x levl of : bar 10/20/50
	finalLongList7, finalShortList7 := l.weekly_XLevel_10_20_50_level_scan()

	//combine multiple lists and remove duplicates
	finalLongList := utils.UniqueStrings(finalLongList1, finalLongList2, finalLongList3, finalLongList4, finalLongList5, finalLongList6, finalLongList7)
	finalShortList := utils.UniqueStrings(finalShortList1, finalShortList2, finalShortList3, finalShortList4, finalShortList5, finalShortList6, finalShortList7)

	return finalLongList, finalShortList
	// printLists(finalLongList, finalShortList)
	// exportToTLS("WBOlevels", finalLongList, finalShortList)
	// fmt.Println()
	// fmt.Println("recent weekly BO levels:")
	// fmt.Println("types of levels: x level, first y level, first channel bo level(channel level)")
	// fmt.Println("range(h/l) BO, range(h/l) adv test + bo of adv level")
	// fmt.Println("weekly bar 10/20/50 levels, weekly bar 10/20/50 x levels")
}

func (l levelScanData) weekly_bar_10_20_50_level() ([]string, []string) {
	finalLongList1 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_10, true, l.inWeek)
	finalShortList1 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_10, false, l.inWeek)
	finalLongList2 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_20, true, l.inWeek)
	finalShortList2 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_20, false, l.inWeek)
	finalLongList3 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_50, true, l.inWeek)
	finalShortList3 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_50, false, l.inWeek)
	//combine multiple lists and remove duplicates
	finalLongList := utils.UniqueStrings(finalLongList1, finalLongList2, finalLongList3)
	finalShortList := utils.UniqueStrings(finalShortList1, finalShortList2, finalShortList3)

	return finalLongList, finalShortList
}

func (l levelScanData) weekly_XLevel_10_20_50_level_scan() ([]string, []string) {
	finalLongList1 := levels.WXLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_10, true, l.inWeek)
	finalShortList1 := levels.WXLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_10, false, l.inWeek)
	finalLongList2 := levels.WXLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_20, true, l.inWeek)
	finalShortList2 := levels.WXLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_20, false, l.inWeek)
	finalLongList3 := levels.WXLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_50, true, l.inWeek)
	finalShortList3 := levels.WXLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_50, false, l.inWeek)

	//combine multiple lists and remove duplicates
	finalLongList := utils.UniqueStrings(finalLongList1, finalLongList2, finalLongList3)
	finalShortList := utils.UniqueStrings(finalShortList1, finalShortList2, finalShortList3)

	return finalLongList, finalShortList
}

// weekly odd levels
// type of levels: pa rev level, pb level, first adv bo level
func (l levelScanData) weekly_odd_level_scan() ([]string, []string) {

	//weekly pa rev level
	finalLongList1 := levels.WPaRevLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList1 := levels.WPaRevLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)

	//weekly pb level
	finalLongList2 := levels.WPBLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList2 := levels.WPBLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)

	//weekly first adv bo level
	finalLongList3 := levels.WFirstAdvBOLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList3 := levels.WFirstAdvBOLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)

	//combine multiple lists and remove duplicates
	finalLongList := utils.UniqueStrings(finalLongList1, finalLongList2, finalLongList3)
	finalShortList := utils.UniqueStrings(finalShortList1, finalShortList2, finalShortList3)

	return finalLongList, finalShortList
	// printLists(finalLongList, finalShortList)
	// exportToTLS("WOddlevels", finalLongList, finalShortList)
	// fmt.Println()
	// fmt.Println("weekly odd levels:")
	// fmt.Println("types of levels: pa rev level, pb level, first adv bo level ")
}

// types of levels: trend seq tl, counter trend seq tl
func (l levelScanData) weekly_seq_tl_level_scan() ([]string, []string) {
	//trend type seq tl level
	finalLongList1 := tl.WSeqTLLevel(l.longList, true, l.inWeek, l.weeklyData, l.dailyData)
	finalShortList1 := tl.WSeqTLLevel(l.shortList, false, l.inWeek, l.weeklyData, l.dailyData)

	//count trend type seq tl level
	finalLongList2 := tl.WCounterSeqTLLevel(l.longList, true, l.inWeek, l.weeklyData, l.dailyData)
	finalShortList2 := tl.WCounterSeqTLLevel(l.shortList, false, l.inWeek, l.weeklyData, l.dailyData)

	//combine multiple lists and remove duplicates
	finalLongList := utils.UniqueStrings(finalLongList1, finalLongList2)
	finalShortList := utils.UniqueStrings(finalShortList1, finalShortList2)

	return finalLongList, finalShortList
	// printLists(finalLongList, finalShortList)
	// exportToTLS("w_seq_tl", finalLongList, finalShortList)
	// fmt.Println()
	// fmt.Println("weekly seq tl levels (recent 1 and 2 pivots)")
	// fmt.Println("types of levels: trend seq tl, counter trend seq tl")
}

func printLists(finalLongList, finalShortList []string) {
	fmt.Println()
	fmt.Println("long:", len(finalLongList))
	fmt.Println(finalLongList)
	fmt.Println("short:", len(finalShortList))
	fmt.Println(finalShortList)
}

func exportToTLS(fileName string, finalLongList, finalShortList []string) {
	utils.WriteSymbolsToTLS(finalLongList, fileName+"_l", "timing")
	utils.WriteSymbolsToTLS(finalShortList, fileName+"_s", "timing")
}
