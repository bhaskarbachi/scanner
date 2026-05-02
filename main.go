package main

import (
	"fmt"
	"scanner/data_process"
	"scanner/indicators"
	"scanner/levels"
	"scanner/timing"
)

func in_week() bool {
	fmt.Println("is it in-week(y/n):")
	var answer string
	fmt.Scan(&answer)
	return answer == "y"
}

func main() {

	//get req data
	inWeek := in_week()
	_ = inWeek

	//getting daily data and weekly data and symbols
	dailyData, weeklyData, symbols, err := data_process.GetData("daily_data.csv")
	if err != nil {
		panic("error getting data:" + err.Error())
	}

	// Calculate all daily and weekly indicators
	dailyIndicators := indicators.GetAllIndicatorsData(dailyData)
	weeklyIndicators := indicators.GetAllIndicatorsData(weeklyData)

	_, _, _ = dailyIndicators, weeklyIndicators, symbols

	//send data to all scans
	//all_scans.ControlScans(inWeek, dailyData, weeklyData, dailyIndicators, weeklyIndicators)

	//scans
	long_list, short_list := timing.Timing(inWeek, dailyData, weeklyData, dailyIndicators.DonchianChannel_5, weeklyIndicators.Macd_12_26_9, false)
	fmt.Println(long_list)
	fmt.Println(short_list)

	my_list1 := levels.WBar5Level(long_list, weeklyData, dailyData, weeklyIndicators.DonchianChannel_5, true, inWeek)
	my_list2 := levels.WBar5Level(short_list, weeklyData, dailyData, weeklyIndicators.DonchianChannel_5, false, inWeek)

	fmt.Println()
	fmt.Println()
	fmt.Println(my_list1)
	fmt.Println(my_list2)

}

// func allSymbols(dailyData schemas.AllSymData) []string {
// 	result := []string{}
// 	for sym := range dailyData {
// 		result = append(result, sym)
// 	}
// 	return result
// }
