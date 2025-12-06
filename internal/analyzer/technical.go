package analyzer

import (
	"sort"

	"github.com/y_awano/chart-dig/internal/model"
)

type TechnicalAnalyzer struct{}

func NewTechnicalAnalyzer() *TechnicalAnalyzer {
	return &TechnicalAnalyzer{}
}

func (ta *TechnicalAnalyzer) CalculateMovingAverage(quotes []model.StockQuote, period int) []float64 {
	if len(quotes) < period {
		return nil
	}

	var ma []float64
	for i := period - 1; i < len(quotes); i++ {
		sum := 0.0
		for j := i - period + 1; j <= i; j++ {
			sum += quotes[j].Close
		}
		ma = append(ma, sum/float64(period))
	}

	return ma
}

func (ta *TechnicalAnalyzer) DetectTrend(quotes []model.StockQuote) string {
	if len(quotes) < 10 {
		return "不明"
	}

	recentQuotes := quotes[len(quotes)-10:]

	var prices []float64
	for _, quote := range recentQuotes {
		prices = append(prices, quote.Close)
	}

	upCount := 0
	downCount := 0

	for i := 1; i < len(prices); i++ {
		if prices[i] > prices[i-1] {
			upCount++
		} else if prices[i] < prices[i-1] {
			downCount++
		}
	}

	if float64(upCount) > float64(downCount)*1.5 {
		return "上昇トレンド"
	} else if float64(downCount) > float64(upCount)*1.5 {
		return "下降トレンド"
	}

	return "横ばい"
}

func (ta *TechnicalAnalyzer) FindSupportLevels(quotes []model.StockQuote, sensitivity float64) []float64 {
	if len(quotes) < 10 {
		return nil
	}

	var lows []float64
	for _, quote := range quotes {
		lows = append(lows, quote.Low)
	}

	sort.Float64s(lows)

	var supportLevels []float64
	for i := 0; i < len(lows); i++ {
		count := 0
		for j := 0; j < len(lows); j++ {
			if abs(lows[i]-lows[j])/lows[i] <= sensitivity {
				count++
			}
		}

		if count >= 3 && !contains(supportLevels, lows[i], sensitivity) {
			supportLevels = append(supportLevels, lows[i])
		}
	}

	if len(supportLevels) > 5 {
		return supportLevels[:5]
	}

	return supportLevels
}

func (ta *TechnicalAnalyzer) FindResistanceLevels(quotes []model.StockQuote, sensitivity float64) []float64 {
	if len(quotes) < 10 {
		return nil
	}

	var highs []float64
	for _, quote := range quotes {
		highs = append(highs, quote.High)
	}

	sort.Float64s(highs)

	var resistanceLevels []float64
	for i := 0; i < len(highs); i++ {
		count := 0
		for j := 0; j < len(highs); j++ {
			if abs(highs[i]-highs[j])/highs[i] <= sensitivity {
				count++
			}
		}

		if count >= 3 && !contains(resistanceLevels, highs[i], sensitivity) {
			resistanceLevels = append(resistanceLevels, highs[i])
		}
	}

	if len(resistanceLevels) > 5 {
		return resistanceLevels[:5]
	}

	return resistanceLevels
}

func (ta *TechnicalAnalyzer) CalculateRSI(quotes []model.StockQuote, period int) float64 {
	if len(quotes) < period+1 {
		return 0
	}

	var gains, losses []float64

	for i := 1; i < len(quotes); i++ {
		change := quotes[i].Close - quotes[i-1].Close
		if change > 0 {
			gains = append(gains, change)
			losses = append(losses, 0)
		} else {
			gains = append(gains, 0)
			losses = append(losses, -change)
		}
	}

	if len(gains) < period {
		return 0
	}

	avgGain := average(gains[len(gains)-period:])
	avgLoss := average(losses[len(losses)-period:])

	if avgLoss == 0 {
		return 100
	}

	rs := avgGain / avgLoss
	rsi := 100 - (100 / (1 + rs))

	return rsi
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func contains(slice []float64, value float64, tolerance float64) bool {
	for _, item := range slice {
		if abs(item-value)/value <= tolerance {
			return true
		}
	}
	return false
}

func average(slice []float64) float64 {
	if len(slice) == 0 {
		return 0
	}

	sum := 0.0
	for _, value := range slice {
		sum += value
	}

	return sum / float64(len(slice))
}