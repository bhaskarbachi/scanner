package levels

import (
	"scanner/schemas"
)

type paRevLevelData struct {
	long                bool
	inWeek              bool
	weeklySingleSymData schemas.SingleSymData
	dailySingleSymData  schemas.SingleSymData
	dailyDataLen        int
	weeklyDataLen       int
	levelIndex          int
	level               float64
	fromWhichBar        int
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

	//from recent 3 to recent 5 th bar
	for i := 3; i < 6; i++ {
		p.fromWhichBar = i
		//update level index and level
		p.levelIndex = p.weeklyDataLen - p.fromWhichBar
		if p.long {
			p.level = p.weeklySingleSymData[p.levelIndex].Low
		} else {
			p.level = p.weeklySingleSymData[p.levelIndex].High
		}

		//is all bars have test of level
		allTests := p.isAllTests()
		if !allTests {
			continue
		}

		if !bigFilter(p.inWeek, p.long, p.levelIndex, p.level, p.weeklySingleSymData, p.dailySingleSymData, p.weeklyDataLen, p.dailyDataLen, true) {
			continue
		}
		return true
	}

	return false
}

// is given bars all test
// one exception for one bar: can be open below and close above (it should not in-week)
func (p *paRevLevelData) isAllTests() bool {

	for i := 1; i < p.fromWhichBar; i++ {
		currTest := isTest(p.long, p.weeklySingleSymData[p.weeklyDataLen-i], p.level)
		//no test
		if !currTest {
			return false
		}
	}
	return true
}
