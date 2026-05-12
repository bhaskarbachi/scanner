package levels

import "scanner/schemas"

type barChannelLevelData struct {
	long                    bool
	inWeek                  bool
	weeklySingleSymData     schemas.SingleSymData
	dailySingleSymData      schemas.SingleSymData
	upperChannel            []float64
	lowerChannel            []float64
	dailyDataLen            int
	weeklyDataLen           int
	recentBarChannelBoIndex int
	channelBODir            bool
	levelIndex              int
	level                   float64
}

// takes list of symbols
// return list of symbols which have weekly bar channl(mostly bar 5) bo level
func WBarChannelLevel(symbols []string, weeklyData, dailyData schemas.AllSymData, weeklyBarChaneel schemas.DonchianChannelData, long bool, inWeek bool) []string {
	result := make([]string, 0)

	for _, sym := range symbols {
		weeklySingleSymData := weeklyData[sym]
		dailySingleSymData := dailyData[sym]

		reqData := barChannelLevelData{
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

		if reqData.isWBarChannelLevel() {
			result = append(result, sym)
		}

	}

	return result
}

// check single sym has w bar 5 level
func (b *barChannelLevelData) isWBarChannelLevel() bool {
	//find recent bar 5 bos
	b.recentBarChannelBoIndex, b.channelBODir = recentWBarChannelBoIndex(b.weeklySingleSymData, b.upperChannel, b.lowerChannel)
	//if recnet weekly bar 5 bo not present
	if b.recentBarChannelBoIndex == -1 {
		return false
	}

	//find first bar channel bo level index
	b.levelIndex = b.wfirstBarChannelBOIndex()
	if b.levelIndex == -1 {
		return false
	}

	//update level
	if b.channelBODir {
		b.level = b.upperChannel[b.levelIndex]
	} else {
		b.level = b.lowerChannel[b.levelIndex]
	}

	if !bigFilter(b.inWeek, b.long, b.levelIndex, b.level, b.weeklySingleSymData, b.dailySingleSymData, b.weeklyDataLen, b.dailyDataLen, false) {
		return false
	}

	return true
}

//------------------------------------------helpers-----------------------------------------

// find bar 5 BO level:
// from bar 5 bo BO: find bar which doesn't bo bar channel
// above index + 2 is bar 5 BO level
// return -1 if we can't find bar 5 BO level
func (b *barChannelLevelData) wfirstBarChannelBOIndex() int {
	for i := b.recentBarChannelBoIndex - 1; i >= 0; i-- {
		currClose := b.weeklySingleSymData[i].Close
		currOpen := b.weeklySingleSymData[i].Open
		currUpper := b.upperChannel[i]
		currLower := b.lowerChannel[i]
		//upper channel BO
		if b.channelBODir {
			variation1 := currClose < currUpper
			variation2 := currClose == currUpper && currOpen <= currUpper
			if variation1 || variation2 {
				return i + 1
			}

		} else {
			//lower channel BO
			variation1 := currClose > currLower
			variation2 := currClose == currLower && currOpen >= currLower
			if variation1 || variation2 {
				return i + 1
			}
		}
	}
	return -1
}
