package scan

func trend(upTrend bool, signal []float64, index int) bool {
	if upTrend {
		return signal[index] > 0
	} else {
		return signal[index] < 0
	}
}

func mom(upTrend bool, macd, signal []float64, index int) bool {
	if upTrend {
		return macd[index] > signal[index]
	} else {
		return macd[index] < signal[index]
	}
}
