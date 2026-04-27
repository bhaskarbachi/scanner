package trigger

import (
	"scanner/schemas"
)

func AllTriggers(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData) ([]string, []string) {
	longList, shortList := []string{}, []string{}
	longTrigger1, shortTrigger1 := AdvTrendFavStrucralReaction(dailyData, dailyIndicators)
	longTrigger2, shortTrigger2 := AdvTrendStructralReactionFailed(dailyData, dailyIndicators)
	longTrigger3, shortTrigger3 := Ema3BendMD(dailyData, dailyIndicators)
	longTrigger4, shortTrigger4 := PatternMD(dailyData, dailyIndicators)
	longTrigger5, shortTrigger5 := WOO_3_6_9_extended_md(dailyData, dailyIndicators, true)
	longTrigger6, shortTrigger6 := WOO_3_6_9_extended_md(dailyData, dailyIndicators, false)
	longTrigger7, shortTrigger7 := WOO_3_6_9_md(dailyData, dailyIndicators, true)
	longTrigger8, shortTrigger8 := WOO_3_6_9_md(dailyData, dailyIndicators, false)

	longTriggers := [][]string{longTrigger1, longTrigger2, longTrigger3, longTrigger4, longTrigger5, longTrigger6, longTrigger7, longTrigger8}
	shortTriggers := [][]string{shortTrigger1, shortTrigger2, shortTrigger3, shortTrigger4, shortTrigger5, shortTrigger6, shortTrigger7, shortTrigger8}

	//long trend
	bigLongList := appendLists(longTriggers...)
	longList = uniqueStrings(bigLongList)
	//short trend
	bigShortList := appendLists(shortTriggers...)
	shortList = uniqueStrings(bigShortList)

	return longList, shortList
}

func appendLists(lists ...[]string) []string {
	result := []string{}
	for _, list := range lists {
		result = append(result, list...)
	}
	return result
}

func uniqueStrings(input []string) []string {
	seen := make(map[string]bool)
	result := []string{}

	for _, v := range input {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
