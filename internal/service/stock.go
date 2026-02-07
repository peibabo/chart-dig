package service

import (
	"context"
	"fmt"
	"time"

	"github.com/y_awano/chart-dig/internal/cache"
	"github.com/y_awano/chart-dig/internal/config"
	"github.com/y_awano/chart-dig/internal/model"
	"github.com/y_awano/chart-dig/pkg/stockapi"
)

type StockService struct {
	apiClient stockapi.Client
	cache     cache.Cache
	config    *config.Config
}

func NewStockService(apiClient stockapi.Client, cacheInstance cache.Cache, cfg *config.Config) *StockService {
	return &StockService{
		apiClient: apiClient,
		cache:     cacheInstance,
		config:    cfg,
	}
}

func (s *StockService) GetCurrentPrice(ctx context.Context, symbol string) (*model.StockData, error) {
	cacheKey := fmt.Sprintf("current_price:%s", symbol)

	if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
		if stockData, ok := cached.(*model.StockData); ok {
			return stockData, nil
		}
	}

	stockData, err := s.apiClient.GetCurrentPrice(symbol)
	if err != nil {
		return nil, fmt.Errorf("failed to get current price: %w", err)
	}

	if err := s.cache.Set(ctx, cacheKey, stockData, s.config.Cache.DefaultTTL); err != nil {
		return stockData, nil
	}

	return stockData, nil
}

func (s *StockService) GetHistoricalData(ctx context.Context, symbol, period string) ([]model.StockQuote, error) {
	cacheKey := fmt.Sprintf("historical:%s:%s", symbol, period)

	if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
		if quotes, ok := cached.([]model.StockQuote); ok {
			return quotes, nil
		}
	}

	quotes, err := s.apiClient.GetHistoricalData(symbol, period)
	if err != nil {
		return nil, fmt.Errorf("failed to get historical data: %w", err)
	}

	cacheTTL := s.config.Cache.DefaultTTL
	if period == "daily" {
		cacheTTL = 5 * time.Minute
	} else if period == "weekly" {
		cacheTTL = 30 * time.Minute
	} else if period == "monthly" {
		cacheTTL = 60 * time.Minute
	}

	if err := s.cache.Set(ctx, cacheKey, quotes, cacheTTL); err != nil {
		return quotes, nil
	}

	return quotes, nil
}

func (s *StockService) GetChartData(ctx context.Context, symbol, period string) (*model.ChartData, error) {
	quotes, err := s.GetHistoricalData(ctx, symbol, period)
	if err != nil {
		return nil, err
	}

	// 移動平均線を計算（5日以下の期間では無効化）
	var movingAverages map[string][]float64
	if period != "1d" && period != "5d" {
		movingAverages = s.calculateMovingAverages(quotes)
	}

	return &model.ChartData{
		Symbol:         symbol,
		Period:         period,
		Data:           quotes,
		MovingAverages: movingAverages,
	}, nil
}

// 移動平均線計算
func (s *StockService) calculateMovingAverages(quotes []model.StockQuote) map[string][]float64 {
	if len(quotes) == 0 {
		return nil
	}

	movingAverages := make(map[string][]float64)

	// データ量に応じて期間を調整
	var periods []int
	dataLength := len(quotes)

	if dataLength >= 75 {
		periods = []int{5, 25, 75}
	} else if dataLength >= 25 {
		periods = []int{5, 25}
	} else if dataLength >= 5 {
		periods = []int{5}
	} else {
		// データが5未満の場合は移動平均線なし
		return movingAverages
	}

	for _, period := range periods {
		ma := s.calculateSMA(quotes, period)
		if len(ma) > 0 {
			movingAverages[fmt.Sprintf("ma%d", period)] = ma
		}
	}

	return movingAverages
}

// 単純移動平均（SMA）計算
func (s *StockService) calculateSMA(quotes []model.StockQuote, period int) []float64 {
	if len(quotes) < period {
		return nil
	}

	sma := make([]float64, len(quotes))

	for i := 0; i < len(quotes); i++ {
		if i < period-1 {
			sma[i] = 0 // 期間に満たない場合は0
			continue
		}

		sum := 0.0
		for j := i - period + 1; j <= i; j++ {
			sum += quotes[j].Close
		}
		sma[i] = sum / float64(period)
	}

	return sma
}