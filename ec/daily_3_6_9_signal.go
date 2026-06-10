package ec

import (
	"scanner/schemas"
)

type reqData struct {
	singleSymData        schemas.SingleSymData
	signal_3_6_9         []float64
	dataLen              int
	bar5Upper, bar5Lower []float64
	signalTrend          bool
	signalBOIndex        int
	isPriceExpandToBar5  bool
	bar5BOsCount         int
}

// daily 3-6-9 signal line ec
func Get3_6_9_signalEc(dailyData schemas.AllSymData, dailyIndicatorData schemas.AllIndicatorsData) ([]string, []string) {
	var longSym, shortSym []string

	for sym, singleSymData := range dailyData {
		//3_6_9 signal data
		signal_3_6_9 := dailyIndicatorData.Macd_3_6_9.Signal[sym]
		dataLen := len(singleSymData)

		req := reqData{
			singleSymData: singleSymData,
			signal_3_6_9:  signal_3_6_9,
			dataLen:       dataLen,
			bar5Upper:     dailyIndicatorData.DonchianChannel_5.Upper[sym],
			bar5Lower:     dailyIndicatorData.DonchianChannel_5.Lower[sym],
		}

		//trend of signal line
		if signal_3_6_9[dataLen-1] > 0 {
			req.signalTrend = true
		} else if signal_3_6_9[dataLen-1] < 0 {
			req.signalTrend = false
		} else {
			continue
		}

		//is it ec
		if req.is_3_6_9_SignalEc() {
			if req.signalTrend {
				longSym = append(longSym, sym)
			} else {
				shortSym = append(shortSym, sym)
			}
		}

	}
	return longSym, shortSym
}

func (r *reqData) is_3_6_9_SignalEc() bool {

	//find recent signal bo of zero
	r.findSinglBOZeroIndex()
	//if no singal bo index present
	if r.signalBOIndex == -1 {
		return false
	}

	//is price expnsion from signal bo index is goes into bar 5 bo
	r.findPriceExpansionIntoBar5()

	//for no price expansion into bar 5 : total bar 5 BO count is 0
	totalReqBar5BOs := 0
	//for price expansion into bar 5: total bar 5 BO count is 1
	if r.isPriceExpandToBar5 {
		totalReqBar5BOs = 1
	}

	//find number of bar 5 BOs from singal bo index
	r.numberOfBar5Bos()

	if r.bar5BOsCount != totalReqBar5BOs {
		return false
	}

	return true
}

// ------------------------------ helpers -------------------------------

// find recent signal bo of zero
// start from last index of data and go backwards
func (r *reqData) findSinglBOZeroIndex() {
	for i := r.dataLen - 1; i >= 0; i-- {
		if r.signalTrend {
			if r.signal_3_6_9[i] < 0 {
				r.signalBOIndex = i + 1
				return
			}
		} else {
			if r.signal_3_6_9[i] > 0 {
				r.signalBOIndex = i + 1
				return
			}
		}

	}

	r.signalBOIndex = -1
}

// is price expnsion from signal bo index is goes into bar 5 bo
func (r *reqData) findPriceExpansionIntoBar5() {

	//min helper functions

	//-- no higher closes
	isNoExpansion := func(index int) bool {
		if r.signalTrend {
			return r.singleSymData[index].Close <= r.singleSymData[index-1].High
		} else {
			return r.singleSymData[index].Close >= r.singleSymData[index-1].Low
		}
	}

	//-- is bar 5 bo
	isBar5Bo := func(index int) bool {
		if r.signalTrend {
			return r.singleSymData[index].Close > r.bar5Upper[index]
		} else {
			return r.singleSymData[index].Close < r.bar5Lower[index]
		}
	}

	for i := r.signalBOIndex; i < r.dataLen; i++ {
		//no expnasion at current index: no higher closes
		if isNoExpansion(i) {
			r.isPriceExpandToBar5 = false
			return
		}

		//is bar 5 BO at current index
		if isBar5Bo(i) {
			r.isPriceExpandToBar5 = true
			return
		}

	}
}

// number of bar 5 bos from signal bo of zero
func (r *reqData) numberOfBar5Bos() {

	//helper functions

	//-- bar 5 bo + reaction
	isBar5BOAndReaction := func(index int) bool {

		currClose := r.singleSymData[index].Close
		nextClose := r.singleSymData[index+1].Close

		if r.signalTrend {
			return currClose > r.bar5Upper[index] && nextClose < r.bar5Upper[index+1]
		} else {
			return currClose < r.bar5Lower[index] && nextClose > r.bar5Lower[index+1]
		}
	}

	for i := r.signalBOIndex; i < r.dataLen-1; i++ {
		//is it bar 5 bo + reaction
		if isBar5BOAndReaction(i) {
			r.bar5BOsCount += 1
		}
	}

	//check last bar is bar 5 bo
	currClose := r.singleSymData[r.dataLen-1].Close
	if r.signalTrend {
		if currClose > r.bar5Upper[r.dataLen-1] {
			r.bar5BOsCount += 1
		}
	} else {
		if currClose < r.bar5Lower[r.dataLen-1] {
			r.bar5BOsCount += 1
		}
	}
}
