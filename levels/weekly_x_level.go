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
// return list of symbols which have weekly x level of given channel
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

		if len(reqData.upperChannel) == 0 {
			continue
		}

		if reqData.isWXLevel() {
			result = append(result, sym)
		}

	}

	return result
}

// check single sym has w x level of give channel
func (x *xLevelData) isWXLevel() bool {
	//find recent bar 5 bos
	var recentBarChannelBoIndex int
	recentBarChannelBoIndex, x.channelBODir = recentWBarChannelBoIndex(x.weeklySingleSymData, x.upperChannel, x.lowerChannel)
	//if recnet weekly bar 5 bo not present
	if recentBarChannelBoIndex <= 0 {
		return false
	}

	//update level index and level
	x.levelIndex = recentBarChannelBoIndex - 1
	if x.channelBODir {
		x.level = x.weeklySingleSymData[x.levelIndex].High
	} else {
		x.level = x.weeklySingleSymData[x.levelIndex].Low
	}

	if !bigFilter(x.inWeek, x.long, x.levelIndex, x.level, x.weeklySingleSymData, x.dailySingleSymData, x.weeklyDataLen, x.dailyDataLen, false) {
		return false
	}

	return true
}

//------------------------------------------helpers-----------------------------------------
