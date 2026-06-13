package trigger

import (
	"scanner/schemas"
)

type woo_data struct {
	macd, signal, signal_or_zero []float64
	dataLen                      int
	singleSymData                schemas.SingleSymData
	wooLen                       int
	upTrend                      bool
}

// woo 3-6-9 md: two bar woo + g-r or r-g in last two bars, one bar woo + g/r-g or r/ in last two bars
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

		//find recent woo len and trend
		req.findWooBOIndex()
		//no woo len
		if req.wooLen == -1 || req.wooLen > 3 {
			continue
		}

		//filter for zero woo: macd need to tight woo(except three bar: where 1 free one allowed at start of woo)
		if !signalWoo && !req.zero_woo_filter() {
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

// find woo len and trend
func (w *woo_data) findWooBOIndex() {
	if w.signal[w.dataLen-1] > 0 && w.macd[w.dataLen-1] < w.signal[w.dataLen-1] {
		for i := w.dataLen - 1; i > 0; i-- {
			//no signal trend
			if w.signal[i] <= 0 {
				w.wooLen = -1 // if no crossover found
				return
			}
			if w.signal[i] > 0 && w.macd[i] < w.signal_or_zero[i] && w.macd[i-1] >= w.signal_or_zero[i-1] {
				w.upTrend = true
				w.wooLen = w.dataLen - i
				return
			}
		}
	} else if w.signal[w.dataLen-1] < 0 && w.macd[w.dataLen-1] > w.signal[w.dataLen-1] {
		for i := w.dataLen - 1; i > 0; i-- {
			//no signal trend
			if w.signal[i] >= 0 {
				w.wooLen = -1 // if no crossover found
				return
			}
			if w.signal[i] < 0 && w.macd[i] > w.signal_or_zero[i] && w.macd[i-1] <= w.signal_or_zero[i-1] {
				w.upTrend = false
				w.wooLen = w.dataLen - i
				return
			}
		}
	}
	//if nothing happens
	w.wooLen = -1
}

// filter for signal woo: macd need to tight woo(except three bar: where 1 free one allowed at start of woo)
func (w *woo_data) zero_woo_filter() bool {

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

	//is it really zero woo or signal woo
	if w.upTrend {
		switch w.wooLen {
		case 1:
			if w.macd[w.dataLen-1] > 0 {
				return false
			}
		case 2, 3:
			if w.macd[w.dataLen-1] > 0 || w.macd[w.dataLen-2] > 0 {
				return false
			}
		}
	} else {
		switch w.wooLen {
		case 1:
			if w.macd[w.dataLen-1] < 0 {
				return false
			}
		case 2, 3:
			if w.macd[w.dataLen-1] < 0 || w.macd[w.dataLen-2] < 0 {
				return false
			}
		}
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
