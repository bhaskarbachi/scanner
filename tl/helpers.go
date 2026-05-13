package tl

import (
	"scanner/schemas"
)

// return list of pivot indexes
// endIndex: where we start and go bacward (from recent to past data)
// howManyPivots: how many pivots enough
// return data has recent pivot at 0, recent-1 pivot at 1 etc.
func findPivotIndices(isHighPivot bool, singleSymData schemas.SingleSymData, endIndex int, howManyPivots int) []int {
	var pivotIndices []int
	var currPivotCount int = 0
	for i := endIndex; i > 0; i-- {

		var isPivot bool
		if isHighPivot {
			currHigh := singleSymData[i].High
			prevHigh := singleSymData[i-1].High
			futHigh := singleSymData[i+1].High
			isPivot = currHigh > prevHigh && currHigh > futHigh
		} else {
			currLow := singleSymData[i].Low
			prevLow := singleSymData[i-1].Low
			futLow := singleSymData[i+1].Low
			isPivot = currLow < prevLow && currLow < futLow
		}

		if isPivot {
			pivotIndices = append(pivotIndices, i)
			currPivotCount++
		}

		if currPivotCount == howManyPivots {
			break
		}

	}
	return pivotIndices
}

// is recent weekly and daily bar touching level
// is recent weekly and daily bar fav close of level
// filter number 1 : in interaction phase of wTL :: weekly double interaction(test / rev of level)
func bigFilter(inWeek, long bool, wTLValues, wTLintoDailyValues []float64, wInteractivePhaseIndex int, weeklySingleSymData, dailySingleSymData schemas.SingleSymData, weeklyDataLen, dailyDataLen int, filterNumber int) bool {
	recentWTValue := wTLValues[weeklyDataLen-1]
	recentWintoDailyValue := wTLintoDailyValues[dailyDataLen-1]

	//is recent weekly and daily bar touching level
	weeklyTouch := levelTouch(recentWTValue, weeklySingleSymData, weeklyDataLen-1, weeklyDataLen)
	dailyTouch := levelTouch(recentWintoDailyValue, dailySingleSymData, dailyDataLen-1, dailyDataLen)
	if !(weeklyTouch && dailyTouch) {
		return false
	}
	//is recent weekly and daily bar fav close of level
	weeklyFavClose := isWeeklyFavClose(recentWTValue, weeklySingleSymData, weeklyDataLen, inWeek, long)
	dailyFavClose := isDailyFavClose(recentWintoDailyValue, dailySingleSymData, dailyDataLen, long)
	if !(weeklyFavClose && dailyFavClose) {
		return false
	}

	// filter number 1 : in interaction phase of wTL :: weekly double interaction(test / rev of level)
	var reqFilter bool
	switch filterNumber {
	case 1:
		reqFilter = wInteraction(wTLValues, wInteractivePhaseIndex, weeklyDataLen, 2, weeklySingleSymData)
	}

	if !reqFilter {
		return false
	}

	return true
}

// filter number 1 : in interaction phase of wTL :: weekly interaction(test / rev of level)
// howManyInteractions: parmeter for how many interactions needed
func wInteraction(wTLValues []float64, wInteractivePhaseIndex, weeklyDataLen, howManyInteractions int, weeklySingleSymData schemas.SingleSymData) bool {

	var numberOfIneractions int
	for i := wInteractivePhaseIndex; i < weeklyDataLen; i++ {

		currBar := weeklySingleSymData[i]
		prevBar := weeklySingleSymData[i-1]
		currLevel := wTLValues[i]
		prevLevel := wTLValues[i-1]

		//test(both directions)
		long_test := isTest(true, currBar, currLevel)
		short_test := isTest(false, currBar, currLevel)

		//rev(both directions)
		long_rev := isRev(true, prevBar, currBar, prevLevel, currLevel)
		short_rev := isRev(false, prevBar, currBar, prevLevel, currLevel)

		if long_test || short_test || long_rev || short_rev {
			numberOfIneractions++
		}

		if howManyInteractions == numberOfIneractions {
			return true
		}
	}
	return false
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

func isRev(long bool, prevBar, currBar schemas.TOHLCV, prevLevel, currLevel float64) bool {
	var condition1, condition2 bool
	if long {
		condition1 = prevBar.Open > prevLevel && prevBar.Close < prevLevel
		condition2 = currBar.Open < currLevel && currBar.Close > currLevel
	} else {
		condition1 = prevBar.Open < prevLevel && prevBar.Close > prevLevel
		condition2 = currBar.Open > currLevel && currBar.Close < currLevel
	}

	return condition1 && condition2
}
