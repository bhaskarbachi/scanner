package indicators

import "scanner/schemas"

func GetAllIndicatorsData(data schemas.AllSymData) schemas.AllIndicatorsData {

	//cal donchain indicators
	donchianChannel_5 := getDonchianChannel(data, 5)
	donchianChannel_10 := getDonchianChannel(data, 10)
	donchianChannel_20 := getDonchianChannel(data, 20)
	donchianChannel_50 := getDonchianChannel(data, 50)

	//calucalting ema indicators
	ema_3 := getEma(data, 3)
	// ema_6 := getEma(data, 6)
	// ema_9 := getEma(data, 9)
	// ema_18 := getEma(data, 18)
	// ema_50 := getEma(data, 50)

	//cal macd indicators
	macd_3_6_9 := getMacd(data, 3, 6, 9)
	macd_12_26_9 := getMacd(data, 12, 26, 9)
	// macd_18_50_9 := getMacd(data, 18, 50, 9)
	// macd_50_100_9 := getMacd(data, 50, 100, 9)
	// macd_100_200_9 := getMacd(data, 100, 200, 9)

	return schemas.AllIndicatorsData{
		DonchianChannel_5:  donchianChannel_5,
		DonchianChannel_10: donchianChannel_10,
		DonchianChannel_20: donchianChannel_20,
		DonchianChannel_50: donchianChannel_50,
		Ema_3:              ema_3,
		Macd_3_6_9:         macd_3_6_9,
		Macd_12_26_9:       macd_12_26_9,
	}
}
