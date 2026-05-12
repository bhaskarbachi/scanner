package scan

import (
	"fmt"
	"scanner/levels"
	"scanner/schemas"
	"scanner/timing"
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
	longTrigger, shortTrigger         []string
	longList, shortList               []string
}

// scan with timing from context and trigger(md) + with variable level(selected by user)
func Level_scans(inWeek bool, weeklyData, dailyData schemas.AllSymData, weeklyIndicators, dailyIndicators schemas.AllIndicatorsData) {
	//all bo timings
	longTiming, shortTiming := timing.AllBOTimings(inWeek, dailyData, weeklyData, dailyIndicators, weeklyIndicators)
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
		longTrigger:      longTrigger,
		shortTrigger:     shortTrigger,
	}

	//update long list and short list with symbols which have both timing(context) and trigger(md)
	myLevelScanData.longList, myLevelScanData.shortList = myLevelScanData.isFinalTrigger()

	//scan types
	for {
		switch scanNumber := selectScansFromList(); scanNumber {
		case 0:
			return
		case 1:
			myLevelScanData.weekly_bar5_level_scan()
		case 2:
			myLevelScanData.weekly_X_level_scan()
		case 3:
			myLevelScanData.weekly_first_Y_level_scan()
		case 4:
			myLevelScanData.weekly_rangeBO_level_scan()
		case 5:
			myLevelScanData.weekly_advTestBO_level_scan()
		case 6:
			myLevelScanData.weekly_paRev_level_scan()
		case 7:
			myLevelScanData.weekly_pb_level_scan()
		case 8:
			myLevelScanData.weekly_first_adv_bo_level_scan()
		case 9:
			myLevelScanData.weekly_bar_10_20_50_level_scan()
		default:
			fmt.Println("wrong number")
		}

	}

}

// should have both cycle timing and trigger(md)
func (l levelScanData) isFinalTrigger() ([]string, []string) {
	var longList, shortList []string
	for sym := range l.weeklyData {
		//up trend
		//any timing present in above three lists
		hasLongTiming := slices.Index(l.longTiming, sym) != -1
		hasLongTrigger := slices.Index(l.longTrigger, sym) != -1
		if hasLongTiming && hasLongTrigger {
			longList = append(longList, sym)
		}

		//down trend
		hasShortTiming := slices.Index(l.shortTiming, sym) != -1
		hasShortTrigger := slices.Index(l.shortTrigger, sym) != -1
		if hasShortTiming && hasShortTrigger {
			shortList = append(shortList, sym)
		}
	}

	return longList, shortList
}

//--------------------------------------heleprs-----------------------------

func (l levelScanData) weekly_bar5_level_scan() {
	finalLongList := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)
	printLists(finalLongList, finalShortList)
	exportToTLS("bar5Level", finalLongList, finalShortList)
}

func (l levelScanData) weekly_X_level_scan() {
	finalLongList := levels.WXLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList := levels.WXLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)
	printLists(finalLongList, finalShortList)
	exportToTLS("xLevel", finalLongList, finalShortList)
}

func (l levelScanData) weekly_first_Y_level_scan() {
	finalLongList := levels.WFirstYLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList := levels.WFirstYLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)
	printLists(finalLongList, finalShortList)
	exportToTLS("firstYLevel", finalLongList, finalShortList)
}

func (l levelScanData) weekly_rangeBO_level_scan() {
	finalLongList := levels.WRangeBOLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList := levels.WRangeBOLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)
	printLists(finalLongList, finalShortList)
	exportToTLS("rangeBOLevel", finalLongList, finalShortList)
}

func (l levelScanData) weekly_advTestBO_level_scan() {
	finalLongList := levels.WAdvLevelBOLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList := levels.WAdvLevelBOLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)
	printLists(finalLongList, finalShortList)
	exportToTLS("advTestBOLevel", finalLongList, finalShortList)
}

func (l levelScanData) weekly_paRev_level_scan() {
	finalLongList := levels.WPaRevLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList := levels.WPaRevLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)
	printLists(finalLongList, finalShortList)
	exportToTLS("paRevLevel", finalLongList, finalShortList)
}

func (l levelScanData) weekly_pb_level_scan() {
	finalLongList := levels.WPBLevel(l.longList, l.weeklyData, l.dailyData, true, l.inWeek)
	finalShortList := levels.WPBLevel(l.shortList, l.weeklyData, l.dailyData, false, l.inWeek)
	printLists(finalLongList, finalShortList)
	exportToTLS("pbLevel", finalLongList, finalShortList)
}

func (l levelScanData) weekly_first_adv_bo_level_scan() {
	finalLongList := levels.WFirstAdvBOLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, true, l.inWeek)
	finalShortList := levels.WFirstAdvBOLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_5, false, l.inWeek)
	printLists(finalLongList, finalShortList)
	exportToTLS("firstAdvBOLevel", finalLongList, finalShortList)
}

func (l levelScanData) weekly_bar_10_20_50_level_scan() {
	finalLongList1 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_10, true, l.inWeek)
	finalShortList1 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_10, false, l.inWeek)
	finalLongList2 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_20, true, l.inWeek)
	finalShortList2 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_20, false, l.inWeek)
	finalLongList3 := levels.WBarChannelLevel(l.longList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_50, true, l.inWeek)
	finalShortList3 := levels.WBarChannelLevel(l.shortList, l.weeklyData, l.dailyData, l.weeklyIndicators.DonchianChannel_50, false, l.inWeek)
	finalLongList := utils.AppendStringLists(finalLongList1, finalLongList2, finalLongList3)
	finalShortList := utils.AppendStringLists(finalShortList1, finalShortList2, finalShortList3)
	finalLongList = utils.UniqueStrings(finalLongList)
	finalShortList = utils.UniqueStrings(finalShortList)
	printLists(finalLongList, finalShortList)
	exportToTLS("bar_10_20_50_Level", finalLongList, finalShortList)
}

func selectScansFromList() int {
	fmt.Println()
	fmt.Println("0. no scan-break scan")
	fmt.Println("select below scans with timing and trigger:")
	fmt.Println("1. weekly_bar5_level scan")
	fmt.Println("2. weekly_x_level scan")
	fmt.Println("3. weekly_first_y_level_scan")
	fmt.Println("4. weekly_rangeBO_level_scan")
	fmt.Println("5. weekly_advTestBO_level_scan")
	fmt.Println("6. weekly_paRev_level_scan")
	fmt.Println("7. weekly_pb_level_scan")
	fmt.Println("8. weekly_first_adv_bo_level_scan")
	fmt.Println("9. weekly_bar10/20/50_level_scan")

	fmt.Print("your choince:")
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
