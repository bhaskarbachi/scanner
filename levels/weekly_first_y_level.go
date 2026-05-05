package levels

import "scanner/schemas"

type yLevelData struct {
	long                bool
	inWeek              bool
	weeklySingleSymData schemas.SingleSymData
	dailySingleSymData  schemas.SingleSymData
	upperChannel        []float64
	lowerChannel        []float64
	dailyDataLen        int
	weeklyDataLen       int
	channelBODir        bool
	levelIndex          int
	level               float64
}

// takes list of symbols
// return list of symbols which have weekly bar channl(mostly bar 5) bo level
func WFirstYLevel(symbols []string, weeklyData, dailyData schemas.AllSymData, weeklyBarChaneel schemas.DonchianChannelData, long bool, inWeek bool) []string {
	result := make([]string, 0)

	for _, sym := range symbols {
		weeklySingleSymData := weeklyData[sym]
		dailySingleSymData := dailyData[sym]

		reqData := yLevelData{
			long:                long,
			inWeek:              inWeek,
			weeklySingleSymData: weeklySingleSymData,
			dailySingleSymData:  dailySingleSymData,
			upperChannel:        weeklyBarChaneel.Upper[sym],
			lowerChannel:        weeklyBarChaneel.Lower[sym],
			dailyDataLen:        len(dailySingleSymData),
			weeklyDataLen:       len(weeklySingleSymData),
		}

		if reqData.isWFirstYLevel() {
			result = append(result, sym)
		}

	}

	return result
}

// check single sym has w bar 5 level
func (y *yLevelData) isWFirstYLevel() bool {
	//find recent bar 5 bos
	var recentBarChannelBoIndex int
	recentBarChannelBoIndex, y.channelBODir = recentWBarChannelBoIndex(y.weeklySingleSymData, y.upperChannel, y.lowerChannel)
	//if recnet weekly bar 5 bo not present
	if recentBarChannelBoIndex <= 0 {
		return false
	}

	//update level index
	y.levelIndex = recentBarChannelBoIndex - 2
	//y level index less than 0
	if y.levelIndex < 0 {
		return false
	}
	//update level
	if y.channelBODir {
		y.level = y.weeklySingleSymData[y.levelIndex].High
	} else {
		y.level = y.weeklySingleSymData[y.levelIndex].Low
	}

	//is y level in expansion phase
	if !y.isYLevelInExapnsion() {
		return false
	}

	if !bigFilter(y.inWeek, y.long, y.levelIndex, y.level, y.weeklySingleSymData, y.dailySingleSymData, y.weeklyDataLen, y.dailyDataLen, false) {
		return false
	}

	return true
}

//-------------------------------------helpers-----------------------------------------------

func (y *yLevelData) isYLevelInExapnsion() bool {
	xLevelClose := y.weeklySingleSymData[y.levelIndex+1].Close
	xLevelOpen := y.weeklySingleSymData[y.levelIndex+1].Open

	var variation1, variation2 bool
	if y.channelBODir {
		variation1 = xLevelClose > y.level
		variation2 = xLevelClose == y.level && xLevelOpen > y.level
	} else {
		variation1 = xLevelClose < y.level
		variation2 = xLevelClose == y.level && xLevelOpen < y.level
	}

	return variation1 || variation2
}
