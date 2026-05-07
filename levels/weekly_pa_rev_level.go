package levels

import "scanner/schemas"

type paRevLevelData struct {
	long                bool
	inWeek              bool
	weeklySingleSymData schemas.SingleSymData
	dailySingleSymData  schemas.SingleSymData
	dailyDataLen        int
	weeklyDataLen       int
	levelIndex          int
	level               float64
}

// takes list of symbols
// return list of symbols which have weekly pa reve level
func WPaRevLevel(symbols []string, weeklyData, dailyData schemas.AllSymData, long bool, inWeek bool) []string {
	result := make([]string, 0)

	for _, sym := range symbols {

		weeklySingleSymData := weeklyData[sym]
		dailySingleSymData := dailyData[sym]

		reqData := paRevLevelData{
			long:                long,
			inWeek:              inWeek,
			weeklySingleSymData: weeklySingleSymData,
			dailySingleSymData:  dailySingleSymData,
			dailyDataLen:        len(dailySingleSymData),
			weeklyDataLen:       len(weeklySingleSymData),
		}

		if reqData.isWPaRevLevel() {
			result = append(result, sym)
		}

	}

	return result
}

// check single sym has w pa rev level
// currrently: double rev level
func (p *paRevLevelData) isWPaRevLevel() bool {

	//update level index and level
	p.levelIndex = p.weeklyDataLen - 3
	if p.long {
		p.level = p.weeklySingleSymData[p.levelIndex].Low
	} else {
		p.level = p.weeklySingleSymData[p.levelIndex].High
	}

	//double test : current and previous bar
	currTest := isTest(p.long, p.weeklySingleSymData[p.weeklyDataLen-1], p.level)
	prevTest := isTest(p.long, p.weeklySingleSymData[p.weeklyDataLen-2], p.level)

	if !(currTest && prevTest) {
		return false
	}

	if !bigFilter(p.inWeek, p.long, p.levelIndex, p.level, p.weeklySingleSymData, p.dailySingleSymData, p.weeklyDataLen, p.dailyDataLen, true) {
		return false
	}

	return true
}
