package tl

import (
	"scanner/schemas"
)

type seqTLData struct {
	long                          bool
	inWeek                        bool
	weeklySingleSymData           schemas.SingleSymData
	dailySingleSymData            schemas.SingleSymData
	dailyDataLen                  int
	weeklyDataLen                 int
	wInteractivePhaseIndex        int
	dInteractivePhaseIndex        int
	wTLValues, WTLintoDailyValues []float64
}

// takes list of symbols
// return list of symbols which have w seq tl level (recent pivot and second recent pivot)
func WSeqTLLevel(symbols []string, long, inWeek bool, weeklyData, dailyData schemas.AllSymData) []string {
	result := make([]string, 0)

	for _, sym := range symbols {

		weeklySingleSymData := weeklyData[sym]
		dailySingleSymData := dailyData[sym]

		reqData := seqTLData{
			long:                long,
			inWeek:              inWeek,
			weeklySingleSymData: weeklySingleSymData,
			dailySingleSymData:  dailySingleSymData,
			dailyDataLen:        len(dailySingleSymData),
			weeklyDataLen:       len(weeklySingleSymData),
		}

		if reqData.isWSeqTLLevel() {
			result = append(result, sym)
		}
	}
	return result
}

// check single sym has w seq TL
func (s *seqTLData) isWSeqTLLevel() bool {

	//find pivots(low pivots for long and high pivots for short)
	var isHighPivot bool
	if s.long {
		// for long low pivots
		isHighPivot = false
	} else {
		// for shorts high pivots
		isHighPivot = true
	}

	//find recent pivots from 3rd recent bar
	//limit: recent two pivots
	pivotIndices := findPivotIndices(isHighPivot, s.weeklySingleSymData, s.weeklyDataLen-3, 2)

	for _, pivotIndex := range pivotIndices {
		anchorIndex, pricePointIndex := pivotIndex, pivotIndex+1
		s.wTLValues, s.wInteractivePhaseIndex = genWeeklyTL(isHighPivot, anchorIndex, pricePointIndex, s.weeklySingleSymData)
		s.WTLintoDailyValues, s.dInteractivePhaseIndex = genWeeklyTLIntoDaily(isHighPivot, anchorIndex, pricePointIndex, s.weeklySingleSymData, s.dailySingleSymData)

		// check if slope is in our direction
		if !s.isFavSlope() {
			continue
		}

		//apply big filter
		// is recent weekly and daily bar touching level
		// is recent weekly and daily bar fav close of level
		// filter number 1 : in interaction phase of wTL :: weekly double interaction(test / rev of level)
		if bigFilter(s.inWeek, s.long, s.wTLValues, s.WTLintoDailyValues, s.wInteractivePhaseIndex, s.weeklySingleSymData, s.dailySingleSymData, s.weeklyDataLen, s.dailyDataLen, 1) {
			return true
		}

	}

	return false
}

// ----------------------------------------- helper functions --------------------------------

// check if slope is not in our direction
func (s *seqTLData) isFavSlope() bool {

	if s.long {
		return s.wTLValues[s.weeklyDataLen-1] > s.wTLValues[s.weeklyDataLen-2]
	} else {
		return s.wTLValues[s.weeklyDataLen-1] < s.wTLValues[s.weeklyDataLen-2]
	}
}
