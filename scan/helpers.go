package scan

import (
	"fmt"
	"scanner/utils"
)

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

func printLists(finalLongList, finalShortList []string) {
	fmt.Println()
	fmt.Println("long:", len(finalLongList))
	fmt.Println(finalLongList)
	fmt.Println("short:", len(finalShortList))
	fmt.Println(finalShortList)
}

func exportToTLS(fileName string, finalLongList, finalShortList []string) {
	utils.WriteSymbolsToTLS(finalLongList, fileName+"_l", "timing")
	utils.WriteSymbolsToTLS(finalShortList, fileName+"_s", "timing")
}
