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
	"strconv"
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
	for {
		switch scanNumber := selectScansFromList(); scanNumber {
		case 0:
			return
		case 1:
			myLevelScanData.weekly_recent_bar5_channel_levels_scan()
		case 2:
			myLevelScanData.weekly_recent_rangeBO_levels_scan()
		case 3:
			myLevelScanData.weekly_paRev_level_scan()
		case 4:
			myLevelScanData.weekly_pb_level_scan()
		case 5:
			myLevelScanData.weekly_first_adv_bo_level_scan()
		case 6:
			myLevelScanData.weekly_bar_10_20_50_level_scan()
		case 7:
			myLevelScanData.weekly_XLevel_10_20_50_level_scan()
		case 8:
			myLevelScanData.weekly_seq_tl_level_scan()
		case 9:
			myLevelScanData.weekly_counter_seq_tl_level_scan()
		default:
			fmt.Println("wrong number")
		}

	}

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

// weekly bar 5 levels
// types of levels: channel level , x level , y level
func (l levelScanData) weekly_recent_bar5_channel_levels_scan() {
	//channel level
	finalLongList1 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList1 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)
	//x level
	finalLongList2 := levels.WXLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList2 := levels.WXLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)
	//first y level
	finalLongList3 := levels.WFirstYLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList3 := levels.WFirstYLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)

	//combine multiple lists and remove duplicates
	finalLongList := utils.UniqueStrings(finalLongList1, finalLongList2, finalLongList3)
	finalShortList := utils.UniqueStrings(finalShortList1, finalShortList2, finalShortList3)
	printLists(finalLongList, finalShortList)
	exportToTLS("bar5ChannelLevels", finalLongList, finalShortList)
	fmt.Println()
	fmt.Println("recent bar 5 channel levels:")
	fmt.Println("types of levels: x level, first y level, first channel bo level(channel level)")
}

// recent weekly range(h/l) bo levels
// types of levels: range bo, range adv test + bo of adv level
func (l levelScanData) weekly_recent_rangeBO_levels_scan() {
	finalLongList1 := levels.WRangeBOLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList1 := levels.WRangeBOLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)
	finalLongList2 := levels.WAdvLevelBOLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList2 := levels.WAdvLevelBOLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)

	//combine multiple lists and remove duplicates
	finalLongList := utils.UniqueStrings(finalLongList1, finalLongList2)
	finalShortList := utils.UniqueStrings(finalShortList1, finalShortList2)
	printLists(finalLongList, finalShortList)
	exportToTLS("rangeBOLevel", finalLongList, finalShortList)
	fmt.Println()
	fmt.Println("recent weekly range(h/l) bo levels:")
	fmt.Println("types of levels: range bo, range adv test + bo of adv level")
}

func (l levelScanData) weekly_paRev_level_scan() {
	finalLongList := levels.WPaRevLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList := levels.WPaRevLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)
	printLists(finalLongList, finalShortList)
	exportToTLS("paRevLevel", finalLongList, finalShortList)
	fmt.Println()
	fmt.Println("recent weekly pa rev level")
}

func (l levelScanData) weekly_pb_level_scan() {
	finalLongList := levels.WPBLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList := levels.WPBLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)
	printLists(finalLongList, finalShortList)
	exportToTLS("pbLevel", finalLongList, finalShortList)
	fmt.Println()
	fmt.Println("weekly pull back level before range bo")
}

func (l levelScanData) weekly_first_adv_bo_level_scan() {
	finalLongList := levels.WFirstAdvBOLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList := levels.WFirstAdvBOLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)
	printLists(finalLongList, finalShortList)
	exportToTLS("firstAdvBOLevel", finalLongList, finalShortList)
	fmt.Println()
	fmt.Println("after recent bar 5 bo:: first adv range(h/l) BO")
}

func (l levelScanData) weekly_bar_10_20_50_level_scan() {
	finalLongList1 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_10, true, l.inWeek)
	finalShortList1 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_10, false, l.inWeek)
	finalLongList2 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_20, true, l.inWeek)
	finalShortList2 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_20, false, l.inWeek)
	finalLongList3 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_50, true, l.inWeek)
	finalShortList3 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_50, false, l.inWeek)
	//combine multiple lists and remove duplicates
	finalLongList4 := utils.UniqueStrings(finalLongList1, finalLongList2, finalLongList3)
	finalShortList4 := utils.UniqueStrings(finalShortList1, finalShortList2, finalShortList3)

	//wbar 5 channel level
	finalLongList5 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList5 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)

	//removing bar 5 channel level symbols from list4
	finalLongList := utils.ExcludingCommonElements(finalLongList4, finalLongList5)
	finalShortList := utils.ExcludingCommonElements(finalShortList4, finalShortList5)

	printLists(finalLongList, finalShortList)
	exportToTLS("bar_10_20_50_Level", finalLongList, finalShortList)
	fmt.Println()
	fmt.Println("recent weekly bar 10/20/50 first BO")
}

func (l levelScanData) weekly_XLevel_10_20_50_level_scan() {
	finalLongList1 := levels.WXLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_10, true, l.inWeek)
	finalShortList1 := levels.WXLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_10, false, l.inWeek)
	finalLongList2 := levels.WXLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_20, true, l.inWeek)
	finalShortList2 := levels.WXLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_20, false, l.inWeek)
	finalLongList3 := levels.WXLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_50, true, l.inWeek)
	finalShortList3 := levels.WXLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_50, false, l.inWeek)

	//combine multiple lists and remove duplicates
	finalLongList4 := utils.UniqueStrings(finalLongList1, finalLongList2, finalLongList3)
	finalShortList4 := utils.UniqueStrings(finalShortList1, finalShortList2, finalShortList3)

	//bar 5 x level
	finalLongList5 := levels.WXLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList5 := levels.WXLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)

	//removing bar 5 x level symbols from list4
	finalLongList := utils.ExcludingCommonElements(finalLongList4, finalLongList5)
	finalShortList := utils.ExcludingCommonElements(finalShortList4, finalShortList5)

	printLists(finalLongList, finalShortList)
	exportToTLS("xLevel_10_20_50_Level", finalLongList, finalShortList)
	fmt.Println()
	fmt.Println("recent weekly bar xLevel of 10/20/50")
}

func (l levelScanData) weekly_seq_tl_level_scan() {
	finalLongList := tl.WSeqTLLevel(l.longList, true, l.inWeek, l.weeklyData, l.dailyData)
	finalShortList := tl.WSeqTLLevel(l.shortList, false, l.inWeek, l.weeklyData, l.dailyData)
	printLists(finalLongList, finalShortList)
	exportToTLS("w_seq_tl", finalLongList, finalShortList)
	fmt.Println()
	fmt.Println("recent weekly seq TL (recent 1 and 2 pivots)")
}

func (l levelScanData) weekly_counter_seq_tl_level_scan() {
	finalLongList := tl.WCounterSeqTLLevel(l.longList, true, l.inWeek, l.weeklyData, l.dailyData)
	finalShortList := tl.WCounterSeqTLLevel(l.shortList, false, l.inWeek, l.weeklyData, l.dailyData)
	printLists(finalLongList, finalShortList)
	exportToTLS("w_counter_seq_tl", finalLongList, finalShortList)
	fmt.Println()
	fmt.Println("recent weekly counter seq TL (recent 1 and 2 pivots)")
}

func selectScansFromList() int {
	fmt.Println()
	fmt.Println("0. no scan-break scan")
	fmt.Println("select below scans with timing and trigger:")
	fmt.Println("1. weekly_recent_bar5_channel_levels_scan")
	fmt.Println("2. weekly_recent_rangeBO_levels_scan")
	fmt.Println("3. weekly_paRev_level_scan")
	fmt.Println("4. weekly_pb_level_scan")
	fmt.Println("5. weekly_first_adv_bo_level_scan")
	fmt.Println("6. weekly_bar10/20/50_level_scan")
	fmt.Println("7. weekly_XLevel_10_20_50_level_scan")
	fmt.Println("8. weekly_seq_tl_level_scan")
	fmt.Println("9. weekly_counter_seq_tl_level_scan")

	fmt.Print("your choice:")
	var numberInput string

	n, err := fmt.Scan(&numberInput)

	if err != nil || n != 1 {
		fmt.Println("Input error:")
		panic(err)
	}

	scanNumber, err := strconv.Atoi(numberInput)
	if err != nil {
		fmt.Println("err converting scan number into string")
		panic(err)
	}

	return scanNumber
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
