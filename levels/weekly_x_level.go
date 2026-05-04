package levels

import "scanner/schemas"

type xLevelData struct {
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
func WXLevel(symbols []string, weeklyData, dailyData schemas.AllSymData, weeklyBarChaneel schemas.DonchianChannelData, long bool, inWeek bool) []string {
	result := make([]string, 0)

	for _, sym := range symbols {
		weeklySingleSymData := weeklyData[sym]
		dailySingleSymData := dailyData[sym]

		reqData := xLevelData{
			long:                long,
			inWeek:              inWeek,
			weeklySingleSymData: weeklySingleSymData,
			dailySingleSymData:  dailySingleSymData,
			upperChannel:        weeklyBarChaneel.Upper[sym],
			lowerChannel:        weeklyBarChaneel.Lower[sym],
			dailyDataLen:        len(dailySingleSymData),
			weeklyDataLen:       len(weeklySingleSymData),
		}

		if reqData.isWXLevel() {
			result = append(result, sym)
		}

	}

	return result
}

// check single sym has w bar 5 level
func (b *xLevelData) isWXLevel() bool {
	//find recent bar 5 bos
	var recentBarChannelBoIndex int
	recentBarChannelBoIndex, b.channelBODir = recentWBarChannelBoIndex(b.weeklySingleSymData, b.upperChannel, b.lowerChannel)
	//if recnet weekly bar 5 bo not present
	if recentBarChannelBoIndex <= 0 {
		return false
	}

	//update level index and level
	b.levelIndex = recentBarChannelBoIndex - 1
	if b.channelBODir {
		b.level = b.weeklySingleSymData[b.levelIndex].High
	} else {
		b.level = b.weeklySingleSymData[b.levelIndex].Low
	}

	if !bigFilter(b.inWeek, b.long, b.levelIndex, b.level, b.weeklySingleSymData, b.dailySingleSymData, b.weeklyDataLen, b.dailyDataLen, false) {
		return false
	}

	return true
}

//------------------------------------------helpers-----------------------------------------
