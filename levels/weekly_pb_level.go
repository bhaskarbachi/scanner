package levels

import "scanner/schemas"

type pbLevelData struct {
	long                bool
	inWeek              bool
	weeklySingleSymData schemas.SingleSymData
	dailySingleSymData  schemas.SingleSymData
	dailyDataLen        int
	weeklyDataLen       int
	howManyBarsLimit    int
	rangeBODir          bool
	rangeBOIndex        int
	levelIndex          int
	level               float64
}

// takes list of symbols
// return list of symbols which have weekly PB(pull back) level
func WPBLevel(symbols []string, weeklyData, dailyData schemas.AllSymData, long bool, inWeek bool) []string {
	result := make([]string, 0)

	for _, sym := range symbols {

		weeklySingleSymData := weeklyData[sym]
		dailySingleSymData := dailyData[sym]

		reqData := pbLevelData{
			long:                long,
			inWeek:              inWeek,
			weeklySingleSymData: weeklySingleSymData,
			dailySingleSymData:  dailySingleSymData,
			dailyDataLen:        len(dailySingleSymData),
			weeklyDataLen:       len(weeklySingleSymData),
			howManyBarsLimit:    4,
		}

		if reqData.isWPBLevel() {
			result = append(result, sym)
		}

	}

	return result
}

// check single sym has w pb level
func (p *pbLevelData) isWPBLevel() bool {
	//find recent range BO in any direction
	p.rangeBOIndex, p.rangeBODir = recentWRangeBoIndex(p.weeklySingleSymData, p.howManyBarsLimit, p.weeklyDataLen, p.inWeek)

	//if recnet weekly range bo not present or zero or
	//given direction is not equal to bo range direction
	//|| p.long != p.rangeBODir
	if p.rangeBOIndex <= 0 {
		return false
	}

	// find recent pivot before range BO index in the direction of range BO dir
	recentPIvotIndex := p.findRecentPivotIndex()
	//no pivot
	if recentPIvotIndex == -1 {
		return false
	}

	//update level index and level
	p.levelIndex = recentPIvotIndex + 1
	if p.rangeBODir {
		p.level = p.weeklySingleSymData[p.levelIndex].High
	} else {
		p.level = p.weeklySingleSymData[p.levelIndex].Low
	}

	//pb level index should not same as range bo level index
	if p.levelIndex == p.rangeBOIndex-1 {
		return false
	}

	if !bigFilter(p.inWeek, p.long, p.levelIndex, p.level, p.weeklySingleSymData, p.dailySingleSymData, p.weeklyDataLen, p.dailyDataLen, false) {
		return false
	}

	return true
}

// find recent pivot before range BO index in the direction of range BO dir
func (p *pbLevelData) findRecentPivotIndex() int {
	for i := p.rangeBOIndex - 1; i > 0; i-- {
		var isPivot bool
		//long bo direction
		if p.rangeBODir {
			currHigh := p.weeklySingleSymData[i].High
			prevHigh := p.weeklySingleSymData[i-1].High
			futHigh := p.weeklySingleSymData[i+1].High

			isPivot = currHigh > prevHigh && currHigh > futHigh

		} else {
			currLow := p.weeklySingleSymData[i].Low
			prevLow := p.weeklySingleSymData[i-1].Low
			futLow := p.weeklySingleSymData[i+1].Low

			isPivot = currLow < prevLow && currLow < futLow
		}

		if isPivot {
			return i
		}
	}
	return -1
}
