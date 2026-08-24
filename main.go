package main

import (
	"fmt"
	"scanner/data_process"
	"scanner/indicators"
	"scanner/scan"
	"time"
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

	start1 := time.Now()
	//getting daily data and weekly data and symbols
	dailyData, weeklyData, symbols, err := data_process.GetData("daily_data.csv")
	if err != nil {
		panic("error getting data:" + err.Error())
	}

	// Calculate all daily and weekly indicators
	dailyIndicators := indicators.GetAllIndicatorsData(dailyData)
	weeklyIndicators := indicators.GetAllIndicatorsData(weeklyData)

	elpased1 := time.Since(start1)
	fmt.Println("time taken for data loading and cal indicators:", elpased1)
	_ = symbols

	//send data to all scans
	//all_scans.ControlScans(inWeek, dailyData, weeklyData, dailyIndicators, weeklyIndicators)

	start2 := time.Now()
	//scans
	//ec of 3_6_9 signal trend + md
	fmt.Println("------------------ec of 3_6_9 signal trend + md-------------------------")
	scan.Ec_3_6_9_scan(dailyData, dailyIndicators)
	fmt.Println()

	//timing scan
	fmt.Println("------------------context bo timing scans-------------------------")
	scan.Level_scans(inWeek, weeklyData, dailyData, weeklyIndicators, dailyIndicators, true)
	fmt.Println()
	fmt.Println("------------------good context without context bo timings scans-------------------------")
	//good contexts without bo timing scan
	scan.Level_scans(inWeek, weeklyData, dailyData, weeklyIndicators, dailyIndicators, false)

	// dataLen := len(weeklyData["NAVA"])
	// fmt.Println(tl.GenWeeklyTL(true, dataLen-5, dataLen-4, weeklyData["NAVA"]))
	elpased2, total_elapsed := time.Since(start2), time.Since(start1)
	fmt.Println("time taken for scans:", elpased2)
	fmt.Println("total time taken:", total_elapsed)
}

// func allSymbols(dailyData schemas.AllSymData) []string {
// 	result := []string{}
// 	for sym := range dailyData {
// 		result = append(result, sym)
// 	}
// 	return result
// }
