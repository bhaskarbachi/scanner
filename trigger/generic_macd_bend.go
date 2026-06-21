package trigger

import (
	"scanner/schemas"
)

// with signal trend of 3-6-9 or mom of 3-6
// adv bend
// or
// pre adv + current fav bend
func macdBend_3_6_9(dailyData schemas.AllSymData, dailyIndicators schemas.AllIndicatorsData) ([]string, []string) {
	//initialize result
	long_list := []string{}
	short_list := []string{}

	for sym, singleSymData := range dailyData {

		dataLen := len(singleSymData)
		macd_3_6_9 := dailyIndicators.Macd_3_6_9.Macd[sym]
		signal_3_6_9 := dailyIndicators.Macd_3_6_9.Signal[sym]

		currMacd := macd_3_6_9[dataLen-1]
		currSignal := signal_3_6_9[dataLen-1]

		// up trend structral reaction
		long_structral_reaction := isStructralReaction(singleSymData, true, dataLen-1)
		short_structral_reaction := isStructralReaction(singleSymData, false, dataLen-1)

		//up trend (mom or signal trend) and structral reaction
		if ((currMacd > currSignal) || (currSignal > 0)) && long_structral_reaction {
			//adv bend
			if macd_3_6_9[dataLen-1] < macd_3_6_9[dataLen-2] {
				long_list = append(long_list, sym)
			} else if macd_3_6_9[dataLen-2] < macd_3_6_9[dataLen-3] {
				long_list = append(long_list, sym)
			}
		}

		//down trend (mom or singal trend) and structral reaction
		if ((currMacd < currSignal) || (currSignal < 0)) && short_structral_reaction {
			//adv bend
			if macd_3_6_9[dataLen-1] > macd_3_6_9[dataLen-2] {
				short_list = append(short_list, sym)
			} else if macd_3_6_9[dataLen-2] > macd_3_6_9[dataLen-3] {
				short_list = append(short_list, sym)
			}
		}
	}
	return long_list, short_list
}
