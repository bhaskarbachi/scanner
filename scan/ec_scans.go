package scan

import (
	"fmt"
	"scanner/ec"
	"scanner/schemas"
	"scanner/trigger"
	"slices"
)

func Ec_3_6_9_scan(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData) {

	//get 3-6-9 ec scans
	ec_l, ec_s := ec.Get3_6_9_signalEc(dailyData, dailyIndicators)
	//triggers(md)
	longTrigger, shortTrigger := trigger.AllTriggers(dailyData, dailyIndicators)

	var finalLongList, finalShortList []string
	for sym := range dailyData {
		if slices.Contains(ec_l, sym) && slices.Contains(longTrigger, sym) {
			finalLongList = append(finalLongList, sym)
		}

		if slices.Contains(ec_s, sym) && slices.Contains(shortTrigger, sym) {
			finalShortList = append(finalShortList, sym)
		}
	}

	printLists(finalLongList, finalShortList)
	var scanName string = "EC_3_6_9_and_md"
	exportToTLS(scanName, finalLongList, finalShortList)
	fmt.Println()
	fmt.Println("ec of 3_6_9 signal trend + md")
}
