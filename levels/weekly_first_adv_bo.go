package levels

import "scanner/schemas"

type firstAdvBOData struct {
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
// return list of symbols which have first adv BO after recent bar 5 bo
func WFirstAdvBOLevel(symbols []string, weeklyData, dailyData schemas.AllSymData, weeklyBarChaneel schemas.DonchianChannelData, long bool, inWeek bool) []string {
	result := make([]string, 0)

	for _, sym := range symbols {
		weeklySingleSymData := weeklyData[sym]
		dailySingleSymData := dailyData[sym]

		reqData := firstAdvBOData{
			long:                long,
			inWeek:              inWeek,
			weeklySingleSymData: weeklySingleSymData,
			dailySingleSymData:  dailySingleSymData,
			upperChannel:        weeklyBarChaneel.Upper[sym],
			lowerChannel:        weeklyBarChaneel.Lower[sym],
			dailyDataLen:        len(dailySingleSymData),
			weeklyDataLen:       len(weeklySingleSymData),
		}

		if reqData.isWFirstAdvBOLevel() {
			result = append(result, sym)
		}

	}

	return result
}

// check single sym has first adv bo after recent bar 5 bo
func (f *firstAdvBOData) isWFirstAdvBOLevel() bool {
	//find recent bar 5 bos
	f.recentBarChannelBoIndex, f.channelBODir = recentWBarChannelBoIndex(f.weeklySingleSymData, f.upperChannel, f.lowerChannel)
	//if recnet weekly bar 5 bo not present
	if f.recentBarChannelBoIndex == -1 {
		return false
	}

	//find first bar channel bo level index
	wfirstAdvBOIndex := f.wfirstAdvBOIndex()
	if wfirstAdvBOIndex == -1 {
		return false
	}

	//make sure it is not in-week
	if f.inWeek && wfirstAdvBOIndex == f.weeklyDataLen-1 {
		return false
	}

	//update level index and level
	f.levelIndex = wfirstAdvBOIndex - 1
	if f.channelBODir {
		f.level = f.weeklySingleSymData[f.levelIndex].Low
	} else {
		f.level = f.weeklySingleSymData[f.levelIndex].High
	}

	if !bigFilter(f.inWeek, f.long, f.levelIndex, f.level, f.weeklySingleSymData, f.dailySingleSymData, f.weeklyDataLen, f.dailyDataLen, false) {
		return false
	}

	return true
}

// find index of adv BO after recent bar 5 bo
func (f *firstAdvBOData) wfirstAdvBOIndex() int {
	for i := f.recentBarChannelBoIndex; i < f.weeklyDataLen; i++ {

		var isAdvBO bool
		currClose := f.weeklySingleSymData[i].Close

		//upper channel BO
		if f.channelBODir {
			isAdvBO = currClose < f.weeklySingleSymData[i-1].Low
		} else {
			isAdvBO = currClose > f.weeklySingleSymData[i-1].High
		}

		if isAdvBO {
			return i
		}
	}
	return -1
}
