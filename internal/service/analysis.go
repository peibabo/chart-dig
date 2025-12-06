package service

import (
	"context"
	"fmt"
	"time"

	"github.com/y_awano/chart-dig/internal/analyzer"
	"github.com/y_awano/chart-dig/internal/cache"
	"github.com/y_awano/chart-dig/internal/config"
	"github.com/y_awano/chart-dig/internal/model"
)

type AnalysisService struct {
	stockService *StockService
	analyzer     *analyzer.TechnicalAnalyzer
	cache        cache.Cache
	config       *config.Config
}

func NewAnalysisService(stockService *StockService, cache cache.Cache, config *config.Config) *AnalysisService {
	return &AnalysisService{
		stockService: stockService,
		analyzer:     analyzer.NewTechnicalAnalyzer(),
		cache:        cache,
		config:       config,
	}
}

func (s *AnalysisService) AnalyzeStock(ctx context.Context, symbol, period string) (*model.AnalysisResult, error) {
	cacheKey := fmt.Sprintf("analysis:%s:%s", symbol, period)

	if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
		if result, ok := cached.(*model.AnalysisResult); ok {
			return result, nil
		}
	}

	quotes, err := s.stockService.GetHistoricalData(ctx, symbol, period)
	if err != nil {
		return nil, fmt.Errorf("failed to get historical data for analysis: %w", err)
	}

	if len(quotes) < 10 {
		return nil, fmt.Errorf("insufficient data for analysis")
	}

	trend := s.analyzer.DetectTrend(quotes)

	supportLevels := s.analyzer.FindSupportLevels(quotes, 0.02)

	resistanceLevels := s.analyzer.FindResistanceLevels(quotes, 0.02)

	ma5 := s.analyzer.CalculateMovingAverage(quotes, 5)
	ma20 := s.analyzer.CalculateMovingAverage(quotes, 20)
	rsi := s.analyzer.CalculateRSI(quotes, 14)

	indicators := make(map[string]interface{})
	indicators["ma5"] = ma5
	indicators["ma20"] = ma20
	indicators["rsi"] = rsi

	result := &model.AnalysisResult{
		Symbol:           symbol,
		Trend:            trend,
		SupportLevels:    supportLevels,
		ResistanceLevels: resistanceLevels,
		Indicators:       indicators,
		Timestamp:        time.Now(),
	}

	cacheTTL := s.config.Cache.DefaultTTL
	if period == "daily" {
		cacheTTL = 10 * time.Minute
	}

	if err := s.cache.Set(ctx, cacheKey, result, cacheTTL); err != nil {
		return result, nil
	}

	return result, nil
}