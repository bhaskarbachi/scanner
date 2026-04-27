package utils

import (
	"scanner/schemas"
	"time"
)

// function to check if two dates are in same week
func SameWeek(date1, date2 time.Time) bool {
	//getting mondays of both weeks
	monday1 := startOfWeek(date1)
	monday2 := startOfWeek(date2)
	//return bool for:both mondays are same or not
	return monday1.Equal(monday2)
}

// helper function to get "date" of starting day of week(monday)
func startOfWeek(date time.Time) time.Time {
	//gettin weekday(sun, mon ,..) converting weekday into integer
	// ex: mon=1, tue=2,....sun=0
	n := int(date.Weekday())
	//for sunday we get 0, but we want 7 to make it to current week
	if n == 0 {
		n = 7
	}
	//returning monday date
	return date.AddDate(0, 0, -n+1)
}

// index of daily bar(stat and end) of given weekly date
func GetDailyBarIndex(weeklyDate time.Time, dailyData schemas.SingleSymData) (int, int) {
	var startIndex, endIndex int
	for i, dailyBar := range dailyData {
		if SameWeek(weeklyDate, dailyBar.Date) {
			startIndex = i
			break
		}
	}

	for i, dailyBar := range dailyData {
		if weeklyDate.Equal(dailyBar.Date) {
			endIndex = i
			break
		}

	}

	return startIndex, endIndex
}
