package main

import (
	"fmt"
	"scanner/data_process"
	"scanner/indicators"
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
	long_list, short_list := timing.Timing(inWeek, dailyData, weeklyData, dailyIndicators.DonchianChannel_5, weeklyIndicators.Macd_3_6_9, false)
	fmt.Println(long_list)
	fmt.Println(short_list)
}
