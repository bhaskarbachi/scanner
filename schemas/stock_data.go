package schemas

import "time"

const SYM_ESTIMATION = 600

type TOHLCV struct {
	Date   time.Time
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume int
}

type SingleSymData []TOHLCV

type AllSymData map[string]SingleSymData

// ClosePrices extracts all close prices as a slice
func (s SingleSymData) ClosePrices() []float64 {
	prices := make([]float64, len(s))
	for i, candle := range s {
		prices[i] = candle.Close
	}
	return prices
}
