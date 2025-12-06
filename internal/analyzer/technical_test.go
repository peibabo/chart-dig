package analyzer

import (
	"testing"

	"github.com/y_awano/chart-dig/internal/model"
)

func TestTechnicalAnalyzer(t *testing.T) {
	analyzer := NewTechnicalAnalyzer()

	quotes := []model.StockQuote{
		{Close: 100.0},
		{Close: 102.0},
		{Close: 104.0},
		{Close: 103.0},
		{Close: 105.0},
		{Close: 107.0},
		{Close: 106.0},
		{Close: 108.0},
		{Close: 110.0},
		{Close: 109.0},
		{Close: 111.0},
		{Close: 113.0},
	}

	t.Run("CalculateMovingAverage", func(t *testing.T) {
		ma := analyzer.CalculateMovingAverage(quotes, 3)

		if len(ma) != 10 {
			t.Fatalf("Expected MA length 10, got %d", len(ma))
		}

		expected := (100.0 + 102.0 + 104.0) / 3
		if ma[0] != expected {
			t.Fatalf("Expected first MA %f, got %f", expected, ma[0])
		}
	})

	t.Run("DetectTrend", func(t *testing.T) {
		trend := analyzer.DetectTrend(quotes)

		if trend != "上昇トレンド" {
			t.Fatalf("Expected upward trend, got %s", trend)
		}

		downwardQuotes := []model.StockQuote{
			{Close: 113.0},
			{Close: 111.0},
			{Close: 109.0},
			{Close: 107.0},
			{Close: 105.0},
			{Close: 103.0},
			{Close: 101.0},
			{Close: 99.0},
			{Close: 97.0},
			{Close: 95.0},
		}

		trend = analyzer.DetectTrend(downwardQuotes)
		if trend != "下降トレンド" {
			t.Fatalf("Expected downward trend, got %s", trend)
		}
	})

	t.Run("FindSupportLevels", func(t *testing.T) {
		testQuotes := []model.StockQuote{
			{Low: 95.0},
			{Low: 96.0},
			{Low: 94.5},
			{Low: 95.5},
			{Low: 105.0},
			{Low: 106.0},
			{Low: 104.5},
			{Low: 105.5},
			{Low: 94.8},
			{Low: 95.2},
			{Low: 104.8},
			{Low: 105.2},
		}

		supportLevels := analyzer.FindSupportLevels(testQuotes, 0.02)

		if len(supportLevels) == 0 {
			t.Fatalf("Expected to find support levels")
		}
	})

	t.Run("CalculateRSI", func(t *testing.T) {
		rsi := analyzer.CalculateRSI(quotes, 5)

		if rsi < 0 || rsi > 100 {
			t.Fatalf("RSI should be between 0 and 100, got %f", rsi)
		}

		if rsi < 50 {
			t.Fatalf("Expected RSI > 50 for upward trend, got %f", rsi)
		}
	})

	t.Run("InsufficientData", func(t *testing.T) {
		shortQuotes := []model.StockQuote{
			{Close: 100.0},
			{Close: 102.0},
		}

		ma := analyzer.CalculateMovingAverage(shortQuotes, 5)
		if ma != nil {
			t.Fatalf("Expected nil for insufficient data")
		}

		trend := analyzer.DetectTrend(shortQuotes)
		if trend != "不明" {
			t.Fatalf("Expected '不明' for insufficient data, got %s", trend)
		}
	})
}