package timing

import (
	"scanner/schemas"
	"scanner/utils"
)

func AllBOTimings(inWeek bool, dailyData, weeklyData schemas.AllSymData, dailyIndicators, weeklyIndicators schemas.AllIndicatorsData) ([]string, []string) {
	//init return lists
	longList, shortList := []string{}, []string{}

	dailyBar5 := dailyIndicators.DonchianChannel_5
	weekly_3_6_9 := weeklyIndicators.Macd_3_6_9
	weekly12_26_9 := weeklyIndicators.Macd_12_26_9
	longBOTiming1, shortBOTiming1 := Timing(inWeek, dailyData, weeklyData, dailyBar5, weekly_3_6_9, true)
	longBOTiming2, shortBOTiming2 := Timing(inWeek, dailyData, weeklyData, dailyBar5, weekly_3_6_9, false)
	longBOTiming3, shortBOTiming3 := Timing(inWeek, dailyData, weeklyData, dailyBar5, weekly12_26_9, false)

	longBOTiming := [][]string{longBOTiming1, longBOTiming2, longBOTiming3}
	shortBOTiming := [][]string{shortBOTiming1, shortBOTiming2, shortBOTiming3}

	bigLongList := utils.AppendStringLists(longBOTiming...)
	bigShortList := utils.AppendStringLists(shortBOTiming...)

	longList = utils.UniqueStrings(bigLongList)
	shortList = utils.UniqueStrings(bigShortList)

	return longList, shortList
}
