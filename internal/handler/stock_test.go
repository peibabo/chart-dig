package handler

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/y_awano/chart-dig/internal/cache"
	"github.com/y_awano/chart-dig/internal/config"
	"github.com/y_awano/chart-dig/internal/model"
	"github.com/y_awano/chart-dig/internal/service"
	"github.com/y_awano/chart-dig/pkg/stockapi"
)

func TestStockHandler(t *testing.T) {
	cfg := &config.Config{
		Cache: config.CacheConfig{
			DefaultTTL: 5 * time.Minute,
		},
	}

	cacheInstance := cache.NewMemoryCache()
	defer cacheInstance.Stop()

	mockClient := stockapi.NewMockClient()
	stockService := service.NewStockService(mockClient, cacheInstance, cfg)
	analysisService := service.NewAnalysisService(stockService, cacheInstance, cfg)

	handler := NewStockHandler(stockService, analysisService)

	app := fiber.New()
	handler.RegisterRoutes(app)

	t.Run("GetCurrentPrice", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/stocks/AAPL/current", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to perform request: %v", err)
		}

		if resp.StatusCode != 200 {
			t.Fatalf("Expected status 200, got %d", resp.StatusCode)
		}

		var result model.StockData
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if result.Symbol != "AAPL" {
			t.Fatalf("Expected symbol AAPL, got %s", result.Symbol)
		}

		if result.Price <= 0 {
			t.Fatalf("Expected price > 0, got %f", result.Price)
		}
	})

	t.Run("GetHistoricalData", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/stocks/AAPL/historical?period=daily", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to perform request: %v", err)
		}

		if resp.StatusCode != 200 {
			t.Fatalf("Expected status 200, got %d", resp.StatusCode)
		}

		var result map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if result["symbol"] != "AAPL" {
			t.Fatalf("Expected symbol AAPL, got %v", result["symbol"])
		}

		if result["period"] != "daily" {
			t.Fatalf("Expected period daily, got %v", result["period"])
		}

		data, ok := result["data"].([]interface{})
		if !ok {
			t.Fatalf("Expected data to be array")
		}

		if len(data) == 0 {
			t.Fatalf("Expected data to have elements")
		}
	})

	t.Run("GetAnalysis", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/stocks/AAPL/analysis?period=daily", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to perform request: %v", err)
		}

		if resp.StatusCode != 200 {
			t.Fatalf("Expected status 200, got %d", resp.StatusCode)
		}

		var result model.AnalysisResult
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if result.Symbol != "AAPL" {
			t.Fatalf("Expected symbol AAPL, got %s", result.Symbol)
		}

		if result.Trend == "" {
			t.Fatalf("Expected trend to be set")
		}

		if result.Indicators == nil {
			t.Fatalf("Expected indicators to be set")
		}
	})

	t.Run("InvalidSymbol", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/stocks//current", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to perform request: %v", err)
		}

		if resp.StatusCode != 404 {
			t.Fatalf("Expected status 404, got %d", resp.StatusCode)
		}
	})

	t.Run("InvalidPeriod", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/stocks/AAPL/historical?period=invalid", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to perform request: %v", err)
		}

		if resp.StatusCode != 400 {
			t.Fatalf("Expected status 400, got %d", resp.StatusCode)
		}
	})
}

func TestCacheIntegration(t *testing.T) {
	cfg := &config.Config{
		Cache: config.CacheConfig{
			DefaultTTL: 100 * time.Millisecond,
		},
	}

	cacheInstance := cache.NewMemoryCache()
	defer cacheInstance.Stop()

	mockClient := stockapi.NewMockClient()
	stockService := service.NewStockService(mockClient, cacheInstance, cfg)

	ctx := context.Background()

	stockData1, err := stockService.GetCurrentPrice(ctx, "AAPL")
	if err != nil {
		t.Fatalf("Failed to get stock data: %v", err)
	}

	stockData2, err := stockService.GetCurrentPrice(ctx, "AAPL")
	if err != nil {
		t.Fatalf("Failed to get stock data from cache: %v", err)
	}

	if stockData1.Timestamp != stockData2.Timestamp {
		t.Fatalf("Expected same timestamp from cache")
	}

	time.Sleep(150 * time.Millisecond)

	stockData3, err := stockService.GetCurrentPrice(ctx, "AAPL")
	if err != nil {
		t.Fatalf("Failed to get stock data after cache expiry: %v", err)
	}

	if stockData1.Timestamp == stockData3.Timestamp {
		t.Fatalf("Expected different timestamp after cache expiry")
	}
}