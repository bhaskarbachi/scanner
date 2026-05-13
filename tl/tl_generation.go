package tl

import (
	"scanner/schemas"
	"time"
)

type tlGenData struct {
	singleSymData                 schemas.SingleSymData
	anchorIndex, pricePoiontIndex int
	anchorPrice, pricePointPrice  float64
	howManyDays                   int
	slope                         float64
}

// return TL values and interactive phase index
func genWeeklyTL(isHighPivot bool, anchorIndex int, pricePointIndex int, singleWeeklyData schemas.SingleSymData) ([]float64, int) {

	// updating anchor price and pirce point price
	// based on high or low pivot with anchor and price point index
	anchorPrice, pricePointPrice := findPrices(isHighPivot, singleWeeklyData, anchorIndex, pricePointIndex)

	reqData := tlGenData{
		singleSymData:    singleWeeklyData,
		anchorIndex:      anchorIndex,
		pricePoiontIndex: pricePointIndex,
		anchorPrice:      anchorPrice,
		pricePointPrice:  pricePointPrice,
	}

	return reqData.genTL()
}

// return TL values and interactive phase index
func genWeeklyTLIntoDaily(isHighPivot bool, anchorIndex int, pricePointIndex int, singleWeeklyData, singleDailyData schemas.SingleSymData) ([]float64, int) {

	// updating anchor price and pirce point price
	// based on high or low pivot with anchor and price point index
	anchorPrice, pricePointPrice := findPrices(isHighPivot, singleWeeklyData, anchorIndex, pricePointIndex)

	//find anchor and price point index of daily for weekly ones(date index)
	dailyAnchorIndex := findAnchorDateInDaily(singleDailyData, singleWeeklyData[anchorIndex].Date)
	dailyPricePointIndex := findPricePointDateInDaily(singleDailyData, singleWeeklyData[pricePointIndex].Date, dailyAnchorIndex)

	reqData := tlGenData{
		singleSymData:    singleDailyData,
		anchorIndex:      dailyAnchorIndex,
		pricePoiontIndex: dailyPricePointIndex,
		anchorPrice:      anchorPrice,
		pricePointPrice:  pricePointPrice,
	}

	return reqData.genTL()
}

// ------------------------------ helper functions ------------------------------------

// return anchor and price point prices(weekly price irrespctive of weekly tl or weekly tl into daily tl)
func findPrices(isHighPivot bool, singleWeeklyData schemas.SingleSymData, anchorIndex, pricePointIndex int) (float64, float64) {
	var anchorPrice, pricePointPrice float64
	if isHighPivot {
		anchorPrice = singleWeeklyData[anchorIndex].High
		pricePointPrice = singleWeeklyData[pricePointIndex].High
	} else {
		anchorPrice = singleWeeklyData[anchorIndex].Low
		pricePointPrice = singleWeeklyData[pricePointIndex].Low
	}
	return anchorPrice, pricePointPrice
}

// find daily anchor for  weekly anchor (weekly date index in daily(index))
func findAnchorDateInDaily(singleDailyData schemas.SingleSymData, anchorDate time.Time) int {
	dailyDataLen := len(singleDailyData)
	for i := dailyDataLen - 1; i >= 0; i-- {
		if singleDailyData[i].Date.Equal(anchorDate) {
			return i
		}
	}
	return -1
}

// find daily price point for  weekly price point (weekly date index in daily(index))
func findPricePointDateInDaily(singleDailyData schemas.SingleSymData, pricePointDate time.Time, dailyAnchorIndex int) int {
	dailyDataLen := len(singleDailyData)
	for i := dailyAnchorIndex + 1; i < dailyDataLen; i++ {
		if singleDailyData[i].Date.Equal(pricePointDate) {
			return i
		}
	}
	return -1
}

// gen tl
func (t *tlGenData) genTL() ([]float64, int) {
	//generate tl values
	dataLen := len(t.singleSymData)
	tl_values := make([]float64, dataLen)

	//slope
	t.slope = (t.pricePointPrice - t.anchorPrice) / float64(t.pricePoiontIndex-t.anchorIndex)
	//how many days tl need to calcuate
	t.howManyDays = dataLen - t.anchorIndex + 1

	genTLValues := t.genTLForNdays()
	//copy gen tl values into zero values slice (from anchor index to end of slice)
	copy(tl_values[t.anchorIndex:], genTLValues)

	//where interactive index start
	interactivePhaseIndex := t.pricePoiontIndex + 1

	return tl_values, interactivePhaseIndex
}

// generate tl values to n days
func (t *tlGenData) genTLForNdays() []float64 {

	genTLValues := make([]float64, t.howManyDays)
	for i := range t.howManyDays {
		nthDay := float64(i)
		genTLValues[i] = (t.slope * nthDay) + t.anchorPrice
	}

	return genTLValues
}
