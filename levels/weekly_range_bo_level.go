package levels

import (
	"scanner/schemas"
)

type rangeBOLevelData struct {
	long                bool
	inWeek              bool
	weeklySingleSymData schemas.SingleSymData
	dailySingleSymData  schemas.SingleSymData
	dailyDataLen        int
	weeklyDataLen       int
	howManyBarsLimit    int
	rangeBODir          bool
	levelIndex          int
	level               float64
}

// takes list of symbols
// return list of symbols which have weekly range bo level
func WRangeBOLevel(symbols []string, weeklyData, dailyData schemas.AllSymData, long bool, inWeek bool) []string {
	result := make([]string, 0)

	for _, sym := range symbols {

		weeklySingleSymData := weeklyData[sym]
		dailySingleSymData := dailyData[sym]

		reqData := rangeBOLevelData{
			long:                long,
			inWeek:              inWeek,
			weeklySingleSymData: weeklySingleSymData,
			dailySingleSymData:  dailySingleSymData,
			dailyDataLen:        len(dailySingleSymData),
			weeklyDataLen:       len(weeklySingleSymData),
			howManyBarsLimit:    4,
		}

		if reqData.isWRangeBOLevel() {
			result = append(result, sym)
		}

	}

	return result
}

// check single sym has w range bo level
func (r *rangeBOLevelData) isWRangeBOLevel() bool {
	var recentRangeBoIndex int
	//find recent range BO in given direction
	recentRangeBoIndex, r.rangeBODir = recentWRangeBoIndex(r.weeklySingleSymData, r.howManyBarsLimit, r.weeklyDataLen, r.inWeek)

	//if recnet weekly range bo not present or zero or
	//given direction is not equal to bo range direction
	//|| r.long != r.rangeBODir
	if recentRangeBoIndex <= 0 {
		return false
	}

	//update level index and level
	r.levelIndex = recentRangeBoIndex - 1
	if r.rangeBODir {
		r.level = r.weeklySingleSymData[r.levelIndex].High
	} else {
		r.level = r.weeklySingleSymData[r.levelIndex].Low
	}

	if !bigFilter(r.inWeek, r.long, r.levelIndex, r.level, r.weeklySingleSymData, r.dailySingleSymData, r.weeklyDataLen, r.dailyDataLen, true) {
		return false
	}

	return true
}
