package trigger

import (
	"fmt"
	"scanner/schemas"
)

type woo_data struct {
	macd, signal, signal_or_zero []float64
	dataLen                      int
	singleSymData                schemas.SingleSymData
	wooLen                       int
	upTrend                      bool
}

// woo 3-6-9 md: two bar woo + g-r or r-g or pa rev in last two bars, one bar woo + r/r-g or g/g-r or pa rev in last two bars
// or three bar woo with three bar rev or one extra bar with pa rev or color rev pattern
// signalWoo: if it is true we look for signal ine other wise zero line woo
func WOO_3_6_9_md(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData, signalWoo bool) ([]string, []string) {

	//initialize result
	long_list := []string{}
	short_list := []string{}

	for sym, singleSymData := range dailyData {
		dataLen := len(singleSymData)

		//macd , signal data
		macd := dailyIndicators.Macd_3_6_9.Macd[sym]
		signal := dailyIndicators.Macd_3_6_9.Signal[sym]

		// if it signal woo: signal_or_zero will be signal
		// else it is zero line
		var signal_or_zero []float64
		if signalWoo {
			signal_or_zero = signal
		} else {
			signal_or_zero = make([]float64, dataLen)
		}

		req := woo_data{
			macd:           macd,
			signal:         signal,
			signal_or_zero: signal_or_zero,
			dataLen:        dataLen,
			singleSymData:  singleSymData,
		}

		//find woo bo index from signal / zero line (and also updates trend
		wooBOIndex := req.findWooBOIndex()
		//no woo BO Index
		if wooBOIndex == -1 {
			continue
		}

		//signal / zero line woo: only 3 bar woo is allowed(from signal / zero)
		wooLen := req.dataLen - wooBOIndex
		if wooLen > 3 {
			continue
		} else {
			req.wooLen = wooLen
		}

		// filter for zero line woo: zero woo start at signal BO
		if !signalWoo && !req.zero_woo_start_at_signal_BO() {
			continue
		}

		//filter for zero line woo: all woo should be in zero woo space
		if !signalWoo && !req.all_woo_in_zero_space() {
			continue
		}

		//patterns in woo
		if !req.isWOOPattPresent() {
			continue
		}

		//should have structral reaction
		if !isStructralReaction(singleSymData, req.upTrend, req.dataLen-1) {
			continue
		}

		//if above all pass add it list according trend
		if req.upTrend {
			long_list = append(long_list, sym)
		} else {
			short_list = append(short_list, sym)
		}

	}

	return long_list, short_list
}

// no need to be extact 3 bars from signal BO of macd(like above), instead it should first zero line woo after that signal BO
func Loose_zero_woo_3_6_9(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData) ([]string, []string) {
	//initialize result
	long_list := []string{}
	short_list := []string{}

	for sym, singleSymData := range dailyData {
		dataLen := len(singleSymData)

		//macd , signal data
		macd := dailyIndicators.Macd_3_6_9.Macd[sym]
		signal := dailyIndicators.Macd_3_6_9.Signal[sym]

		//only zero line
		signal_or_zero := make([]float64, dataLen)

		req := woo_data{
			macd:           macd,
			signal:         signal,
			signal_or_zero: signal_or_zero,
			dataLen:        dataLen,
			singleSymData:  singleSymData,
		}

		//find woo bo index from signal / zero line (and also updates trend)
		wooBOIndex := req.findWooBOIndex()
		//no woo BO Index
		if wooBOIndex == -1 {
			continue
		}

		//signal / zero line woo: only 3 bar woo is allowed(from signal / zero)
		wooLen := req.dataLen - wooBOIndex
		if wooLen > 3 {
			continue
		} else {
			req.wooLen = wooLen
		}

		// filter for zero line woo: after signal bo of macd >> only one zero line bo of macd is allowed
		if !req.oneZeroBOAfterSignalBO() {
			continue
		}

		//filter for zero line woo: all woo should be in zero woo space
		if !req.all_woo_in_zero_space() {
			continue
		}

		//patterns in woo
		if !req.isWOOPattPresent() {
			continue
		}

		//should have structral reaction
		if !isStructralReaction(singleSymData, req.upTrend, req.dataLen-1) {
			continue
		}

		//if above all pass add it list according trend
		if req.upTrend {
			long_list = append(long_list, sym)
		} else {
			short_list = append(short_list, sym)
		}

	}

	return long_list, short_list
}

// ----------------------------------------------------- helper functions ------------------------------------

// find woo bo index from signal / zero line and also updates trends in it
func (w *woo_data) findWooBOIndex() int {
	if w.signal[w.dataLen-1] > 0 && w.macd[w.dataLen-1] < w.signal[w.dataLen-1] {
		for i := w.dataLen - 1; i > 0; i-- {
			//no signal trend
			if w.signal[i] <= 0 {
				// if no crossover found
				return -1
			}
			if w.signal[i] > 0 && w.macd[i] < w.signal_or_zero[i] && w.macd[i-1] >= w.signal_or_zero[i-1] {
				w.upTrend = true
				return i
			}
		}
	} else if w.signal[w.dataLen-1] < 0 && w.macd[w.dataLen-1] > w.signal[w.dataLen-1] {
		for i := w.dataLen - 1; i > 0; i-- {
			//no signal trend
			if w.signal[i] >= 0 {
				// if no crossover found
				return -1
			}
			if w.signal[i] < 0 && w.macd[i] > w.signal_or_zero[i] && w.macd[i-1] <= w.signal_or_zero[i-1] {
				w.upTrend = false
				return i
			}
		}
	}
	//if nothing happens
	return -1
}

// filter for signal woo: zero woo start at signal BO and all woo should be in zero woo space
func (w *woo_data) zero_woo_start_at_signal_BO() bool {

	//zero woo should start at signal woo
	if w.upTrend {
		if w.macd[w.dataLen-w.wooLen-1] < w.signal[w.dataLen-w.wooLen-1] {
			return false
		}
	} else {
		if w.macd[w.dataLen-w.wooLen-1] > w.signal[w.dataLen-w.wooLen-1] {
			return false
		}
	}
	return true
}

// filter for zero woo: all woo should in zero woo space
func (w *woo_data) all_woo_in_zero_space() bool {

	for i := w.dataLen - w.wooLen; i < w.dataLen; i++ {
		notInSpace := false
		if w.upTrend {
			notInSpace = w.macd[i] > 0
		} else {
			notInSpace = w.macd[i] < 0
		}

		if notInSpace {
			return false
		}
	}
	return true
}

// filter: after signal bo of macd >> only one zero line bo of macd is allowed
func (w *woo_data) oneZeroBOAfterSignalBO() bool {

	signalBOIndex := -1
	//find recent signal BO index
	for i := w.dataLen - 2; i >= 0; i-- {
		isBO := false
		if w.upTrend {
			isBO = w.macd[i] > w.signal[i]
		} else {
			isBO = w.macd[i] < w.signal[i]
		}
		if isBO {
			signalBOIndex = i + 1
			break
		}
	}

	//no signal BO
	if signalBOIndex == -1 {
		fmt.Println("here")
		return false
	}

	//from signal BO : macd should bo zero line only one time
	zeroBOCount := 0
	for i := signalBOIndex; i < w.dataLen; i++ {
		isZeroBO := false
		if w.upTrend {
			isZeroBO = w.macd[i] < 0 && w.macd[i-1] >= 0
		} else {
			isZeroBO = w.macd[i] > 0 && w.macd[i-1] <= 0
		}

		if isZeroBO {
			zeroBOCount += 1
		}

	}

	//zro BO count should be 1
	if zeroBOCount > 1 {
		return false
	}
	return true
}

// for two bar woo: two bar pattern(r-g for long, g-r for short)
// for one bar woo: one or bar two bar pattern(r-g/r for long, g-r/g for short)
func (w *woo_data) isWOOPattPresent() bool {
	currentClose := w.singleSymData[w.dataLen-1].Close
	previousClose := w.singleSymData[w.dataLen-2].Close
	currentOpen := w.singleSymData[w.dataLen-1].Open
	previousOpen := w.singleSymData[w.dataLen-2].Open

	currHigh := w.singleSymData[w.dataLen-1].High
	currLow := w.singleSymData[w.dataLen-1].Low
	prevHigh := w.singleSymData[w.dataLen-2].High
	prevLow := w.singleSymData[w.dataLen-2].Low
	prev2High := w.singleSymData[w.dataLen-3].High
	prev2Low := w.singleSymData[w.dataLen-3].Low
	if w.upTrend {

		//color patterns
		r_g := previousClose < previousOpen && currentClose > currentOpen
		r := currentClose < currentOpen

		//pa rev
		pa_rev1 := currLow < prevLow && currentClose >= prevLow && currentOpen > prevLow
		pa_rev2 := currLow < prevLow && currentClose > prevLow && currentOpen >= prevLow
		pa_rev := pa_rev1 || pa_rev2

		//three bar rev pattern
		basic_cond := prev2Low < prevLow && currLow < prevLow
		type1 := currLow < prevLow && ((currentClose > prevLow && currentOpen >= prevLow) || (currentClose >= prevLow && currentOpen > prevLow))
		type2 := currLow < prev2Low && ((currentClose > prev2Low && currentOpen >= prev2Low) || (currentClose >= prev2Low && currentOpen > prev2Low))
		three_bar_rev := basic_cond && type1 && type2

		//one extra bar + rev pattern (for three bar woo)
		extra_bar_rev := (r_g || pa_rev) && currentClose > prev2Low

		switch w.wooLen {
		case 1:
			return r_g || r || pa_rev
		case 2:
			return r_g || pa_rev
		case 3:
			return three_bar_rev || extra_bar_rev
		}
	} else {

		//color patterns
		g_r := previousClose > previousOpen && currentClose < currentOpen
		g := currentClose > currentOpen

		//pa rev
		pa_rev1 := currHigh > prevHigh && currentClose <= prevHigh && currentOpen < prevHigh
		pa_rev2 := currHigh > prevHigh && currentClose < prevHigh && currentOpen <= prevHigh

		pa_rev := pa_rev1 || pa_rev2
		//three bar rev pattern
		basic_cond := prev2High > prevHigh && currHigh > prevHigh
		type1 := currHigh > prevHigh && ((currentClose < prevHigh && currentOpen <= prevHigh) || (currentClose <= prevHigh && currentOpen < prevHigh))
		type2 := currHigh > prev2High && ((currentClose < prev2High && currentOpen <= prev2High) || (currentClose <= prev2High && currentOpen < prev2High))
		three_bar_rev := basic_cond && type1 && type2

		//one extra bar + rev pattern (for three bar woo)
		extra_bar_rev := (g_r || pa_rev) && currentClose < prev2High

		switch w.wooLen {
		case 1:
			return g_r || g || pa_rev
		case 2:
			return g_r || pa_rev
		case 3:
			return three_bar_rev || extra_bar_rev
		}
	}
	panic("it should not be here")
}
