package unconfir

import (
	"scanner/schemas"
)

type reqData struct {
	inWeek        bool
	symbol        string
	dataLen       int
	singleSymData schemas.SingleSymData
	macd          []float64
	upperChannel  []float64
	lowerChannel  []float64
	upTrend       bool
	macdBOIndex   int
	bar5BOIndices []int
}

// GetUnconfirmatinSymbols returns the two lists of symbols with unconfirmation in long trend and short trend
// long means: up trend with unconfirmation, short means: down trend with unconfirmation
func GetUnconfirmatinSymbols(inWeek bool, data schemas.AllSymData, macdData schemas.MacdData, barChannelData schemas.DonchianChannelData) ([]string, []string) {

	//list of symbols with unconfirmation
	long_unconfirmationSymbols := make([]string, 0)
	short_unconfirmationSymbols := make([]string, 0)

	//loop thorugh all symbols
	for sym, singleSymData := range data {

		//prepare reqData for each symbol
		req := reqData{
			inWeek:        inWeek,
			symbol:        sym,
			dataLen:       len(singleSymData),
			singleSymData: singleSymData,
			macd:          macdData.Macd[sym],
			upperChannel:  barChannelData.Upper[sym],
			lowerChannel:  barChannelData.Lower[sym],
			upTrend:       macdData.Macd[sym][len(macdData.Macd[sym])-1] > 0, //if current macd is greater than 0, it is up trend, otherwise it is down trend
		}

		if req.unconfirmation() {
			if req.upTrend {
				long_unconfirmationSymbols = append(long_unconfirmationSymbols, sym)
			} else {
				short_unconfirmationSymbols = append(short_unconfirmationSymbols, sym)
			}
		}

	}

	return long_unconfirmationSymbols, short_unconfirmationSymbols
}

// unconfirmation in up trend
func (r *reqData) unconfirmation() bool {

	//find recent macd cross zero line
	macdCrossZeroIndex := r.findMacdCrossZero()
	if macdCrossZeroIndex == -1 {
		return false
	}
	//update reqData with macd BO index
	r.macdBOIndex = macdCrossZeroIndex

	//find bar 5 BO after macd cross zero line
	bar5BOIndices := r.findBarChannelBOAfterMacdCrossZero()
	//filter: if there is less than 2 bar 5 BO after macd cross zero line, it is not a valid for unconfirmation
	if len(bar5BOIndices) < 2 {
		return false
	}
	//update reqData with bar 5 BO indices
	r.bar5BOIndices = bar5BOIndices

	if r.upTrend {
		isUnconfirmed, _ := r.findLongUnconfirmation()
		return isUnconfirmed
	} else {
		isUnconfirmed, _ := r.findShortUnconfirmation()
		return isUnconfirmed
	}

}

// return the index of recent macd cross zero line, -1 if not found
func (r reqData) findMacdCrossZero() int {

	//find recent macd BO of zero line
	for i := r.dataLen - 1; i > 0; i-- {

		var condition bool
		if r.upTrend {
			condition = r.macd[i] > 0 && r.macd[i-1] <= 0
		} else {
			condition = r.macd[i] < 0 && r.macd[i-1] >= 0
		}

		if condition {
			return i
		}

	}
	return -1
}

func (r reqData) findBarChannelBOAfterMacdCrossZero() []int {

	indices := make([]int, 0, r.dataLen-r.macdBOIndex)

	for i := r.macdBOIndex; i < r.dataLen-2; i++ {
		curr := r.singleSymData[i]
		next := r.singleSymData[i+1]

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
			indices = append(indices, i)
		}
	}

	// Handle last bar
	last := r.dataLen - 1

	if r.upTrend {
		lastUpper := r.upperChannel[last]
		if r.singleSymData[last].Close > lastUpper {
			indices = append(indices, last)
		}
	} else {
		lastLower := r.lowerChannel[last]
		if r.singleSymData[last].Close < lastLower {
			indices = append(indices, last)
		}
	}

	return indices
}

// unconfirmation in up trend
// return true if there is unconfirmation, false if there is no unconfirmation
// if there is unconfirmation, also return true if it is last bar 5 BO, false if it is not last bar 5 BO
func (r reqData) findLongUnconfirmation() (bool, bool) {

	//start from second bar channel BO
	for i := 1; i < len(r.bar5BOIndices); i++ {
		//is bar 5 high greater than max of all previous highs(not bar 5 highs, but all highs before current bar 5 after macd cross zero line)
		bar5Index := r.bar5BOIndices[i]
		bar5High := r.singleSymData[bar5Index].High

		maxPrevHighIndex := r.findMaxHighIndexBefore(bar5Index)

		//filter: if bar 5 high is not greater than max of all previous highs, it is not a valid unconfirmation, continue to check next bar 5 BO
		if bar5High < r.singleSymData[maxPrevHighIndex].High {
			continue
		}

		//what is max of macd before and from current bar 5
		maxMacdBefore := r.findMaxMacdValueFromIndexes(r.macdBOIndex, bar5Index)
		maxMacdFromBar5 := r.findMaxMacdValueFromIndexes(bar5Index, r.dataLen)

		//is it last bar 5 BO?
		var isRecentBar5 bool
		if i == len(r.bar5BOIndices)-1 {
			isRecentBar5 = true
		}

		//if current macd max is less than previous macd max, it is a valid unconfirmation, return true
		if maxMacdFromBar5 < maxMacdBefore {
			//is in week
			if !r.isInWeek(isRecentBar5) {
				return false, false
			}

			if isRecentBar5 {
				return true, true
			}
			return true, false
		}
	}
	return false, false
}

// unconfirmation in down trend
// return true if there is unconfirmation, false if there is no unconfirmation
// if there is unconfirmation, also return true if it is last bar 5 BO, false if it is not last bar 5 BO
func (r reqData) findShortUnconfirmation() (bool, bool) {

	//start from second bar channel BO
	for i := 1; i < len(r.bar5BOIndices); i++ {
		//is bar 5 low less than min of all previous lows(not bar 5 lows, but all lows before current bar 5 after macd cross zero line)
		bar5Index := r.bar5BOIndices[i]
		bar5Low := r.singleSymData[bar5Index].Low

		minPrevLowIndex := r.findMinLowIndexBefore(bar5Index)

		//filter: if bar 5 low is not less than min of all previous lows, it is not a valid unconfirmation, continue to check next bar 5 BO
		if bar5Low > r.singleSymData[minPrevLowIndex].Low {
			continue
		}

		//what is min of macd before and from current bar 5
		minMacdBefore := r.findMinMacdValueFromIndexes(r.macdBOIndex, bar5Index)
		minMacdFromBar5 := r.findMinMacdValueFromIndexes(bar5Index, r.dataLen)

		//is it last bar 5 BO?
		var isRecentBar5 bool
		if i == len(r.bar5BOIndices)-1 {
			isRecentBar5 = true
		}

		//if current macd min is greater than previous macd min, it is a valid unconfirmation, return true
		if minMacdFromBar5 > minMacdBefore {
			//is in week
			if !r.isInWeek(isRecentBar5) {
				return false, false
			}

			if isRecentBar5 {
				return true, true
			}
			return true, false
		}
	}
	return false, false
}

// find the max high before the given index, only consider bars after macd cross zero line
func (r reqData) findMaxHighIndexBefore(currentIndex int) int {

	maxHigh := r.singleSymData[r.macdBOIndex].High
	maxIndex := r.macdBOIndex
	for i := r.macdBOIndex + 1; i < currentIndex; i++ {
		if r.singleSymData[i].High >= maxHigh {
			maxHigh = r.singleSymData[i].High
			maxIndex = i
		}
	}
	return maxIndex
}

// find the min low before the given index, only consider bars after macd cross zero line
func (r reqData) findMinLowIndexBefore(currentIndex int) int {

	minLow := r.singleSymData[r.macdBOIndex].Low
	minIndex := r.macdBOIndex
	for i := r.macdBOIndex + 1; i < currentIndex; i++ {
		if r.singleSymData[i].Low <= minLow {
			minLow = r.singleSymData[i].Low
			minIndex = i
		}
	}
	return minIndex
}

// max macd value from given indexes
// end index is exclusive
func (r reqData) findMaxMacdValueFromIndexes(start int, end int) float64 {
	maxMacd := r.macd[start]
	for i := start + 1; i < end; i++ {
		if r.macd[i] > maxMacd {
			maxMacd = r.macd[i]
		}
	}
	return maxMacd
}

// min macd value from given indexes
// end index is exclusive
func (r reqData) findMinMacdValueFromIndexes(start int, end int) float64 {
	minMacd := r.macd[start]
	for i := start + 1; i < end; i++ {
		if r.macd[i] < minMacd {
			minMacd = r.macd[i]
		}
	}
	return minMacd
}

func (r reqData) isInWeek(isRecentBar5 bool) bool {
	//filter:if in week and is recent + last bar is bar 5 BO, it is not a valid unconfirmation, return false
	if r.inWeek && isRecentBar5 {
		lastBarIndex := r.dataLen - 1
		lastBar5BOIndex := r.bar5BOIndices[len(r.bar5BOIndices)-1]
		if lastBarIndex == lastBar5BOIndex {
			return false
		}
	}
	return true
}
