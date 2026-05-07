package levels

import "scanner/schemas"

type advTestLevelBOData struct {
	long                bool
	inWeek              bool
	weeklySingleSymData schemas.SingleSymData
	dailySingleSymData  schemas.SingleSymData
	dailyDataLen        int
	weeklyDataLen       int
	howManyBarsLimit    int
	advTestBODir        bool
	levelIndex          int
	level               float64
}

// takes list of symbols
// return list of symbols which have weekly adv test then fav bo of that level
func WAdvLevelBOLevel(symbols []string, weeklyData, dailyData schemas.AllSymData, long bool, inWeek bool) []string {
	result := make([]string, 0)

	for _, sym := range symbols {

		weeklySingleSymData := weeklyData[sym]
		dailySingleSymData := dailyData[sym]

		reqData := advTestLevelBOData{
			long:                long,
			inWeek:              inWeek,
			weeklySingleSymData: weeklySingleSymData,
			dailySingleSymData:  dailySingleSymData,
			dailyDataLen:        len(dailySingleSymData),
			weeklyDataLen:       len(weeklySingleSymData),
			howManyBarsLimit:    4,
		}

		if reqData.isWAdvLevelBOLevel() {
			result = append(result, sym)
		}

	}

	return result
}

// check single sym has weekly adv test then fav bo of that level
func (a *advTestLevelBOData) isWAdvLevelBOLevel() bool {
	var recentAdvTestBO int
	//find recent range BO in given direction
	recentAdvTestBO, a.advTestBODir = recentWAdvLevelBOIndex(a.weeklySingleSymData, a.howManyBarsLimit, a.weeklyDataLen, a.inWeek, a.long)

	//if recnet weekly range less than 1 or 1
	//given direction is not equal to bo range direction
	//|| a.long != a.advTestBODir
	if recentAdvTestBO <= 1 {
		return false
	}

	//update level index and level
	a.levelIndex = recentAdvTestBO - 2
	if a.advTestBODir {
		a.level = a.weeklySingleSymData[a.levelIndex].High
	} else {
		a.level = a.weeklySingleSymData[a.levelIndex].Low
	}

	//don't have any range bo from level index
	//find recent range BO in given direction
	recentRangeBoIndex, _ := recentWRangeBoIndex(a.weeklySingleSymData, a.howManyBarsLimit, a.weeklyDataLen, a.inWeek)
	if !(recentRangeBoIndex < recentAdvTestBO) {
		return false
	}

	if !bigFilter(a.inWeek, a.long, a.levelIndex, a.level, a.weeklySingleSymData, a.dailySingleSymData, a.weeklyDataLen, a.dailyDataLen, true) {
		return false
	}

	return true
}
