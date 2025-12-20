package handler

import (
	"strings"
	"sync"
	"github.com/gofiber/fiber/v2"
	"github.com/y_awano/chart-dig/internal/service"
)

type StockHandler struct {
	stockService    *service.StockService
	analysisService *service.AnalysisService
}

func NewStockHandler(stockService *service.StockService, analysisService *service.AnalysisService) *StockHandler {
	return &StockHandler{
		stockService:    stockService,
		analysisService: analysisService,
	}
}

func (h *StockHandler) GetCurrentPrice(c *fiber.Ctx) error {
	symbol := c.Params("symbol")
	if symbol == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "symbol parameter is required",
		})
	}

	stockData, err := h.stockService.GetCurrentPrice(c.Context(), symbol)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(stockData)
}

func (h *StockHandler) GetHistoricalData(c *fiber.Ctx) error {
	symbol := c.Params("symbol")
	if symbol == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "symbol parameter is required",
		})
	}

	period := c.Query("period", "1mo")

	validPeriods := map[string]bool{
		"1d": true, "5d": true, "1mo": true, "6mo": true,
		"ytd": true, "1y": true, "5y": true, "max": true,
	}
	if !validPeriods[period] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "period must be one of: 1d, 5d, 1mo, 6mo, ytd, 1y, 5y, max",
		})
	}

	quotes, err := h.stockService.GetHistoricalData(c.Context(), symbol, period)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"symbol": symbol,
		"period": period,
		"data":   quotes,
	})
}

func (h *StockHandler) GetChartData(c *fiber.Ctx) error {
	symbol := c.Params("symbol")
	if symbol == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "symbol parameter is required",
		})
	}

	period := c.Query("period", "1mo")

	validPeriods := map[string]bool{
		"1d": true, "5d": true, "1mo": true, "6mo": true,
		"ytd": true, "1y": true, "5y": true, "max": true,
	}
	if !validPeriods[period] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "period must be one of: 1d, 5d, 1mo, 6mo, ytd, 1y, 5y, max",
		})
	}

	chartData, err := h.stockService.GetChartData(c.Context(), symbol, period)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(chartData)
}

func (h *StockHandler) GetAnalysis(c *fiber.Ctx) error {
	symbol := c.Params("symbol")
	if symbol == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "symbol parameter is required",
		})
	}

	period := c.Query("period", "1mo")

	validPeriods := map[string]bool{
		"1d": true, "5d": true, "1mo": true, "6mo": true,
		"ytd": true, "1y": true, "5y": true, "max": true,
	}
	if !validPeriods[period] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "period must be one of: 1d, 5d, 1mo, 6mo, ytd, 1y, 5y, max",
		})
	}

	analysis, err := h.analysisService.AnalyzeStock(c.Context(), symbol, period)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(analysis)
}

func (h *StockHandler) GetMultipleStocks(c *fiber.Ctx) error {
	symbols := c.Query("symbols")
	if symbols == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "symbols parameter is required (comma-separated)",
		})
	}

	period := c.Query("period", "1mo")
	validPeriods := map[string]bool{
		"1d": true, "5d": true, "1mo": true, "6mo": true,
		"ytd": true, "1y": true, "5y": true, "max": true,
	}
	if !validPeriods[period] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "period must be one of: 1d, 5d, 1mo, 6mo, ytd, 1y, 5y, max",
		})
	}

	symbolList := strings.Split(symbols, ",")
	for i := range symbolList {
		symbolList[i] = strings.TrimSpace(symbolList[i])
	}

	type stockResult struct {
		Symbol   string      `json:"symbol"`
		Current  interface{} `json:"current"`
		Chart    interface{} `json:"chart"`
		Analysis interface{} `json:"analysis"`
		Error    string      `json:"error,omitempty"`
	}

	results := make([]stockResult, len(symbolList))
	var wg sync.WaitGroup

	for i, symbol := range symbolList {
		wg.Add(1)
		go func(index int, sym string) {
			defer wg.Done()

			result := stockResult{Symbol: sym}

			// 現在価格取得
			if current, err := h.stockService.GetCurrentPrice(c.Context(), sym); err == nil {
				result.Current = current
			}

			// チャートデータ取得
			if chart, err := h.stockService.GetChartData(c.Context(), sym, period); err == nil {
				result.Chart = chart
			}

			// 分析データ取得
			if analysis, err := h.analysisService.AnalyzeStock(c.Context(), sym, period); err == nil {
				result.Analysis = analysis
			}

			results[index] = result
		}(i, symbol)
	}

	wg.Wait()

	return c.JSON(fiber.Map{
		"period": period,
		"data":   results,
	})
}

func (h *StockHandler) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	stocks := api.Group("/stocks")
	stocks.Get("/:symbol/current", h.GetCurrentPrice)
	stocks.Get("/:symbol/historical", h.GetHistoricalData)
	stocks.Get("/:symbol/chart", h.GetChartData)
	stocks.Get("/:symbol/analysis", h.GetAnalysis)
	stocks.Get("/multiple", h.GetMultipleStocks)
}