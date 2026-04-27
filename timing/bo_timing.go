package timing

import (
	"scanner/schemas"
	"scanner/utils"
)

type reqData struct {
	inWeek              bool
	weeklySingleSymData schemas.SingleSymData
	dailySingleSymData  schemas.SingleSymData
	upperChannel        []float64
	lowerChannel        []float64
	firstLine           []float64
	secondLine          []float64
	weeklyDataLen       int
	dailyDataLen        int
	upTrend             bool
	timingBOIndex       int
}

// Timing returns the two lists of symbols with timing in long trend and short trend
// long means: up trend with timing, short means: down trend with timing
// if zeroLine is true, we will use zero line as second line for timing, otherwise we will use signal line as second line for timing
// parameters are all weekly unless specified as daily
func Timing(inWeek bool, daily_data, weekly_data schemas.AllSymData, dailyBarChannel schemas.DonchianChannelData, weeklyMacdData schemas.MacdData, zeroLine bool) ([]string, []string) {
	//initialize long and short lists
	var longList []string
	var shortList []string

	//loop thorugh weekly data
	for sym, singleSymWeeklyData := range weekly_data {

		//get the corresponding daily data for the symbol
		singleSymDailyData := daily_data[sym]

		//require the necessary data for the symbol
		req := reqData{
			inWeek:              inWeek,
			weeklySingleSymData: singleSymWeeklyData,
			dailySingleSymData:  singleSymDailyData,
			upperChannel:        dailyBarChannel.Upper[sym],
			lowerChannel:        dailyBarChannel.Lower[sym],
			firstLine:           weeklyMacdData.Macd[sym],
			weeklyDataLen:       len(singleSymWeeklyData),
			dailyDataLen:        len(singleSymDailyData),
		}

		//if zeroLine is true, we will use zero line as second line for timing
		if zeroLine {
			req.secondLine = make([]float64, len(req.firstLine))
		} else {
			req.secondLine = weeklyMacdData.Signal[sym]
		}

		//check if it is timing for the symbol
		if req.isItTiming() {
			if req.upTrend {
				longList = append(longList, sym)
			} else {
				shortList = append(shortList, sym)
			}
		}

	}
	return longList, shortList
}

// func for checking if it is timing
// also filtering timing with 2 filters : filter 1 :: limiting number of weekly bars from timing BO,
// filter 2 :: no adv close BO
// return true if it is timing, otherwise return false
func (r *reqData) isItTiming() bool {
	//if it is in week , recent bar will be datalen-2 or else datalen-1
	var recentBar int
	if r.inWeek {
		recentBar = r.weeklyDataLen - 2
	} else {
		recentBar = r.weeklyDataLen - 1
	}

	//update the uptrend status(if it is long it will be true, if it is short it will be false)
	r.upTrend = r.firstLine[recentBar] > r.secondLine[recentBar]

	//find the timing BO index
	timingBOIndex := r.findTimingBOIndex()
	//if there is no timing BO, return false
	if timingBOIndex == -1 {
		return false
	}

	//if bo is at recent bar + 1 return false
	if timingBOIndex == recentBar+1 {
		return false
	}
	//update the timing BO index
	r.timingBOIndex = timingBOIndex

	//bar channel bo in daily: is one time allowed
	if !r.onlyOneDailybarChannelBO() {
		return false
	}

	//filter 1 :: limiting number of weekly bars from timing BO
	if !r.filter1(4) {
		return false
	}

	//filter 2 :: no adv close bo
	//from timing we don't any adv close bo of prev low
	if !r.filter2() {
		return false
	}

	return true

}

// find recent BO of first and second line, return -1 if not found
func (r *reqData) findTimingBOIndex() int {
	for i := len(r.firstLine) - 1; i > 0; i-- {

		currFirst := r.firstLine[i]
		prevFirst := r.firstLine[i-1]
		currSecond := r.secondLine[i]
		prevSecond := r.secondLine[i-1]

		if r.upTrend {
			if currFirst > currSecond && prevFirst <= prevSecond {
				return i
			}
		} else {
			if currFirst < currSecond && prevFirst >= prevSecond {
				return i
			}
		}
	}
	return -1 // return -1 if no breakout is found
}

// func for checking if there is only one daily bar channel BO after timing BO
// if there is no daily bar channel BO after timing BO, it is valid for timing, return true
// if there is only one daily bar channel BO after timing BO, it is valid for timing, return true
// if there are more than one daily bar channel BO after timing BO:
//
//	if any of the daily bar channel BO is crossed by price of later daily bar, it is not valid for timing, return false
//	else it is valid for timing, return true
func (r *reqData) onlyOneDailybarChannelBO() bool {
	//first and last index of the timing week bar in daily data
	startIndex, endIndex := utils.GetDailyBarIndex(r.weeklySingleSymData[r.timingBOIndex].Date, r.dailySingleSymData)

	//find bar channel bo in timing bar
	firstBarChannelBOIndex := r.barChannelBOInTimingBar(startIndex, endIndex)

	//if bar 5 bo not in timing bar we go for remaining daily bars
	if firstBarChannelBOIndex == -1 {
		firstBarChannelBOIndex = r.barChannelBOafterTimingBar(endIndex + 1)
	}

	//if bar channel bo is not found in remaining daily bars:no bar 5 BO, return true for valid for timing
	if firstBarChannelBOIndex == -1 {
		return true
	}

	//find index price return to channel
	indexOfReturn := r.indexOfPriceReturnToChannel(firstBarChannelBOIndex + 1)
	//if price does not return to channel, it is a consider as 1 bar 5 BO channel, return true for valid for timing
	if indexOfReturn == -1 {
		return true
	}

	//if price return to channel, find list of bar 5 BO from index of return to recent bar and number of bar 5 BO
	listOfBar5BO := r.indicesOfBar5BO(indexOfReturn + 1)

	//find any bar 5 BO is crossed first bar 5 BO, return false for invalid for timing
	//it is daily process
	if r.isAnyBar5BOCrossedFirstBar5BO(firstBarChannelBOIndex, listOfBar5BO) {
		return false
	}

	return true
}

// function to find bar channel bo in timing bar
func (r *reqData) barChannelBOInTimingBar(startIndex, endIndex int) int {
	//find bar channel bo from endIndex to startIndex
	for i := endIndex; i >= startIndex; i-- {
		if r.upTrend {
			if r.dailySingleSymData[i].Close > r.upperChannel[i] {
				return i
			}
		} else {
			if r.dailySingleSymData[i].Close < r.lowerChannel[i] {
				return i
			}
		}
	}
	return -1
}

// function to find bar channel bo after timing bar
func (r *reqData) barChannelBOafterTimingBar(startIndex int) int {
	//find bar channel bo from start index to recent bar
	for i := startIndex; i < r.dailyDataLen-1; i++ {
		if r.upTrend {
			if r.dailySingleSymData[i].Close > r.upperChannel[i] {
				return i
			}
		} else {
			if r.dailySingleSymData[i].Close < r.lowerChannel[i] {
				return i
			}
		}
	}
	return -1
}

// func to find index price return to channel
func (r *reqData) indexOfPriceReturnToChannel(startIndex int) int {
	//find index price return to channel from start index to recent bar
	for i := startIndex; i < r.dailyDataLen-1; i++ {
		currClose := r.dailySingleSymData[i].Close
		currOpen := r.dailySingleSymData[i].Open
		if r.upTrend {
			condtion1 := currClose < r.upperChannel[i]
			condtion2 := currClose == r.upperChannel[i] && currOpen <= r.upperChannel[i]
			if condtion1 || condtion2 {
				return i
			}
		} else {
			condtion1 := currClose > r.lowerChannel[i]
			condtion2 := currClose == r.lowerChannel[i] && currOpen >= r.lowerChannel[i]
			if condtion1 || condtion2 {
				return i
			}
		}
	}
	return -1
}

// func to find list of indices of bar 5 BO from index of return to recent bar
func (r *reqData) indicesOfBar5BO(indexOfReturn int) []int {
	//find list of bar 5 BO from index of return to recent bar
	listOfBar5BO := []int{}
	for i := indexOfReturn; i < r.dailyDataLen-1; i++ {
		curr := r.dailySingleSymData[i]
		next := r.dailySingleSymData[i+1]

		var isBreakout, reentered bool
		if r.upTrend {
			currUpper := r.upperChannel[i]
			nextUpper := r.upperChannel[i+1]

			isBreakout = curr.Close > currUpper
			reentered = next.Close < nextUpper || (next.Close == nextUpper && next.Open <= nextUpper)
		} else {
			currLower := r.lowerChannel[i]
			nextLower := r.lowerChannel[i+1]

			isBreakout = curr.Close < currLower
			reentered = next.Close > nextLower || (next.Close == nextLower && next.Open >= nextLower)
		}

		if isBreakout && reentered {
			listOfBar5BO = append(listOfBar5BO, i)
		}
	}
	return listOfBar5BO
}

// func for finding any bar 5 BO is crossed first bar 5 BO
func (r *reqData) isAnyBar5BOCrossedFirstBar5BO(firstBar5BOIndex int, listOfBar5BO []int) bool {
	for _, bar5BOIndex := range listOfBar5BO {
		if r.upTrend {
			if r.dailySingleSymData[bar5BOIndex].High > r.dailySingleSymData[firstBar5BOIndex].High {
				return true
			}
		} else {
			if r.dailySingleSymData[bar5BOIndex].Low < r.dailySingleSymData[firstBar5BOIndex].Low {
				return true
			}
		}
	}
	return false
}

// func for : filter 1 :: limiting number of weekly bars from timing BO
// if we have close BO at indexOfCloseBO, from indexOfCloseBO to recent bar : count should be given limit or less
// if we don't have close BO : from timing BO to current bar : count should be given limit or less
// note: if we only accept upto 2 consective close BO, it is not valid for timing
func (r *reqData) filter1(limit int) bool {
	//find index of close bo from timing to recent bar
	indexOfCloseBO := -1
	for i := r.timingBOIndex; i < r.weeklyDataLen-1; i++ {
		currClose := r.weeklySingleSymData[i].Close

		if r.upTrend {
			if currClose > r.weeklySingleSymData[i-1].High {
				indexOfCloseBO = i
				break
			}
		} else {
			if currClose < r.weeklySingleSymData[i-1].Low {
				indexOfCloseBO = i
				break
			}
		}
	}

	if indexOfCloseBO == -1 {
		//if we don't have close bo : from close BO to current bar : count should be 5 or less
		return r.weeklyDataLen-indexOfCloseBO <= limit
	}

	//find real close BO (if we have consective close BOs)
	howManyUpdates := 0
	for i := indexOfCloseBO + 1; i < r.weeklyDataLen-1; i++ {
		currClose := r.weeklySingleSymData[i].Close
		if r.upTrend {
			if currClose > r.weeklySingleSymData[i-1].High {
				indexOfCloseBO = i
				howManyUpdates++
			} else {
				break
			}
		} else {
			if currClose < r.weeklySingleSymData[i-1].Low {
				indexOfCloseBO = i
				howManyUpdates++
			} else {
				break
			}
		}
	}

	//if update more than 2 times, it is not valid for timing
	if howManyUpdates > 1 {
		return false
	}

	//if we have close bo : from close BO to current bar : count should be 5 or less
	return r.weeklyDataLen-indexOfCloseBO <= limit
}

// filter 2 :: no adv close bo
// from timing we don't any adv close bo of prev low
func (r *reqData) filter2() bool {

	for i := r.timingBOIndex; i < r.weeklyDataLen-1; i++ {
		currClose := r.weeklySingleSymData[i].Close

		if r.upTrend {
			if currClose < r.weeklySingleSymData[i-1].Low {
				return false
			}
		} else {
			if currClose > r.weeklySingleSymData[i-1].High {
				return false
			}
		}
	}
	return true
}
