package trigger

import (
	"scanner/schemas"
)

func AllTriggers(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData) ([]string, []string) {
	// longList, shortList := []string{}, []string{}
	// longTrigger1, shortTrigger1 := AdvTrendFavMom(dailyData, dailyIndicators)
	// longTrigger2, shortTrigger2 := Ema3BendMD(dailyData, dailyIndicators)
	// longTrigger3, shortTrigger3 := PatternMD(dailyData, dailyIndicators)
	// longTrigger4, shortTrigger4 := WOO_3_6_9_md(dailyData, dailyIndicators, true)
	// longTrigger5, shortTrigger5 := WOO_3_6_9_md(dailyData, dailyIndicators, false)
	// longTrigger6, shortTrigger6 := Loose_zero_woo_3_6_9(dailyData, dailyIndicators)

	// longTriggers := [][]string{longTrigger1, longTrigger2, longTrigger3, longTrigger4, longTrigger5, longTrigger6}
	// shortTriggers := [][]string{shortTrigger1, shortTrigger2, shortTrigger3, shortTrigger4, shortTrigger5, shortTrigger6}

	// //combine multiple lists and remove duplicate ones
	// longList = utils.UniqueStrings(longTriggers...)
	// shortList = utils.UniqueStrings(shortTriggers...)

	longList, shortList := macdBend_3_6_9(dailyData, dailyIndicators)

	return longList, shortList
}
