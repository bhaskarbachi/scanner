package levels

import "scanner/schemas"

// returns recent bar 5 bo and direction of that bo as bool
// true for long and false for short for direction
// if no bo returns -1, false
func recentWBarChannelBoIndex(weeklySingleSymData schemas.SingleSymData, upperChannel, lowerChannel []float64) (int, bool) {
	for i := len(weeklySingleSymData) - 1; i >= 0; i-- {
		currClose := weeklySingleSymData[i].Close
		// upper channel BO
		if currClose > upperChannel[i] {
			return i, true
		}
		// lower channel BO
		if currClose < lowerChannel[i] {
			return i, false
		}
	}
	return -1, false
}

// returns range BO index and direction of that bo as bool
// true for long and false for short for direction
// if no bo returns -1, false
func recentWRangeBoIndex(weeklySingleSymData schemas.SingleSymData, limit, weeklyDataLen int, inWeek bool) (int, bool) {

	rangeBOIndex := -1
	rangeDirection := false
	for i := weeklyDataLen - 1; i >= weeklyDataLen-limit; i-- {
		currClose := weeklySingleSymData[i].Close
		prevHigh := weeklySingleSymData[i-1].High
		prevLow := weeklySingleSymData[i-1].Low

		// previous high range bo
		if currClose > prevHigh {
			rangeBOIndex = i
			rangeDirection = true
			break
		}
		// previous low range bo
		if currClose < prevLow {
			rangeBOIndex = i
			rangeDirection = false
			break
		}
	}
	//make sure bo is not in  in-week
	if inWeek && weeklyDataLen-1 == rangeBOIndex {
		return -1, false
	}

	return rangeBOIndex, rangeDirection
}

// returns range BO index and direction of that bo as bool
// true for long and false for short for direction
// if no bo returns -1, false
func recentWAdvLevelBOIndex(weeklySingleSymData schemas.SingleSymData, limit, weeklyDataLen int, inWeek, long bool) (int, bool) {

	rangeBOIndex := -1
	rangeDirection := false
	for i := weeklyDataLen - 1; i >= weeklyDataLen-limit; i-- {
		currClose := weeklySingleSymData[i].Close
		prevHigh2 := weeklySingleSymData[i-2].High
		prevLow2 := weeklySingleSymData[i-2].Low

		//prev 2 bar range bo
		if long {
			bo := currClose > prevHigh2
			//previous bar is adv test of previous 2 bar
			advTest := isTest(!long, weeklySingleSymData[i-1], prevHigh2)
			//prev bar should adv test of prev 2 high
			if !(bo && advTest) {
				continue
			}

			rangeBOIndex = i
			rangeDirection = true
			break
		} else {
			bo := currClose < prevLow2
			//previous bar is adv test of previous 2 bar
			advTest := isTest(!long, weeklySingleSymData[i-1], prevLow2)
			//prev bar should adv test of prev 2 high
			if !(bo && advTest) {
				continue
			}
			rangeBOIndex = i
			rangeDirection = false
			break
		}
	}
	//make sure bo is not in  in-week
	if inWeek && weeklyDataLen-1 == rangeBOIndex {
		return -1, false
	}

	return rangeBOIndex, rangeDirection
}

// is recent weekly and daily bar touching level
// is recent weekly and daily bar fav close of level
// filters: one filte should be true
// filter 1: from level to recent bar we should all bars touch the level
// filter 2: should have at least 3 recent bars should touch
// filter 3: 2 bars fav test
func bigFilter(inWeek, long bool, levelIndex int, level float64, weeklySingleSymData, dailySingleSymData schemas.SingleSymData, weeklyDataLen, dailyDataLen int, onlyFilter1 bool) bool {

	//is recent weekly and daily bar touching level
	weeklyTouch := levelTouch(level, weeklySingleSymData, weeklyDataLen-1, weeklyDataLen)
	dailyTouch := levelTouch(level, dailySingleSymData, dailyDataLen-1, dailyDataLen)
	if !(weeklyTouch && dailyTouch) {
		return false
	}

	//is recent weekly and daily bar fav close of level
	weeklyFavClose := isWeeklyFavClose(level, weeklySingleSymData, weeklyDataLen, inWeek, long)
	dailyFavClose := isDailyFavClose(level, dailySingleSymData, dailyDataLen, long)
	if !(weeklyFavClose && dailyFavClose) {
		return false
	}

	//filters: one filte should be true
	//filter 1: from level to recent bar we should all bars touch the level

	filter1 := levelTouch(level, weeklySingleSymData, levelIndex, weeklyDataLen)
	_ = filter1

	if onlyFilter1 {
		return filter1
	}

	//is it strched: more than 1 time gap series between level touch
	streched := isStreched(weeklySingleSymData, level, levelIndex, weeklyDataLen, 2)

	//filter 2: should have at least 3 recent bars should touch
	var filter2 bool
	if levelIndex <= weeklyDataLen-3 {
		filter2 = levelTouch(level, weeklySingleSymData, weeklyDataLen-3, weeklyDataLen)
	}

	//filter 3: 2 bars fav test
	var filter3 bool
	if levelIndex <= weeklyDataLen-2 {
		currTest := isTest(long, weeklySingleSymData[weeklyDataLen-1], level)
		prevTest := isTest(long, weeklySingleSymData[weeklyDataLen-2], level)

		filter3 = currTest && prevTest
	}

	return filter1 || (filter2 && !streched) || (filter3 && !streched)
}

// ---------------------------- helper to above functions---------------------------------------
// if any bar not touching given level from start to end-1 will return false
// other wise returns true
// end it is not included
func levelTouch(level float64, singleSymData schemas.SingleSymData, start, end int) bool {
	for i := start; i < end; i++ {
		currHigh := singleSymData[i].High
		currLow := singleSymData[i].Low

		if !(currHigh >= level && currLow <= level) {
			return false
		}
	}
	return true
}

// is weekly recent bar fav close of given level
// two cases : one is in week (work done by inWeekFavCloseOfLevel function)
// other is end of week(work done by favCloseOfLevel which can be used for daily fav close as well)
func isWeeklyFavClose(level float64, singleSymData schemas.SingleSymData, dataLen int, inweek bool, long bool) bool {

	currClose := singleSymData[dataLen-1].Close
	currOpen := singleSymData[dataLen-1].Open
	//if it is in week:
	if inweek {
		return inWeekFavCloseOfLevel(long, singleSymData, level, dataLen)
	} else {
		//if it is end of weeek: just fav close
		return favCloseOfLevel(long, currClose, currOpen, level)
	}
}

// is daily recent bar fav close of given level
func isDailyFavClose(level float64, singleSymData schemas.SingleSymData, dataLen int, long bool) bool {
	currClose := singleSymData[dataLen-1].Close
	currOpen := singleSymData[dataLen-1].Open

	return favCloseOfLevel(long, currClose, currOpen, level)
}

// helpeful for weekly and daily cases
// close fav side of level or
// close == level and open fav side of level
func favCloseOfLevel(long bool, currClose, currOpen, level float64) bool {

	var variation1, variation2 bool
	if long {
		variation1 = currClose > level
		variation2 = currClose == level && currOpen > level
	} else {
		variation1 = currClose < level
		variation2 = currClose == level && currOpen < level
	}
	return variation1 || variation2
}

// deals with inweek fav close of level cases
// case1: fav side open
// case 2 : adv side open >> in this case we look for prev bar fav close of level(work done by favCloseOfLevel func)
func inWeekFavCloseOfLevel(long bool, singleSymData schemas.SingleSymData, level float64, dataLen int) bool {
	currClose := singleSymData[dataLen-1].Close
	currOpen := singleSymData[dataLen-1].Open
	prevClose := singleSymData[dataLen-2].Close
	prevOpen := singleSymData[dataLen-2].Open

	recentBarFavCloseOfLevel := func() bool {
		if long {
			subvar1 := currClose > level && currOpen >= level
			subvar2 := currClose >= level && currOpen > level
			return subvar1 || subvar2
		} else {
			subvar1 := currClose < level && currOpen <= level
			subvar2 := currClose <= level && currOpen < level
			return subvar1 || subvar2
		}
	}

	if long {
		//if open fav side of level
		if currOpen >= level {
			return recentBarFavCloseOfLevel()
		} else if currOpen < level && currClose > level {
			//previous bar should close fav side of level
			return favCloseOfLevel(long, prevClose, prevOpen, level)
		}

	} else {
		//if open fav side of level
		if currOpen <= level {
			return recentBarFavCloseOfLevel()
		} else if currOpen > level && currClose < level {
			//previous bar should close fav side of level
			return favCloseOfLevel(long, prevClose, prevOpen, level)
		}
	}

	return false
}

func isTest(long bool, singleBar schemas.TOHLCV, level float64) bool {
	var variation1, variation2 bool
	if long {
		variation1 = singleBar.Close > level && singleBar.Open >= level && singleBar.Low <= level
		variation2 = singleBar.Close >= level && singleBar.Open > level && singleBar.Low <= level
	} else {
		variation1 = singleBar.Close < level && singleBar.Open <= level && singleBar.High >= level
		variation2 = singleBar.Close <= level && singleBar.Open < level && singleBar.High >= level
	}
	return variation1 || variation2
}

// asks how many gaps ok between touchings
// threshold: if it equal to threshold we stretched
// it return true if we it is stretched
func isStreched(singleSymData schemas.SingleSymData, level float64, levelIndex, dataLen, threshold int) bool {

	var gapCount int
	var isRecetlyCounted bool
	for i := levelIndex; i < dataLen; i++ {
		if !levelTouch(level, singleSymData, i, i+1) {
			if isRecetlyCounted {
				isRecetlyCounted = false
			} else {
				gapCount++
				isRecetlyCounted = true
			}
		}

		if gapCount == threshold {
			return true
		}

	}
	return false
}
