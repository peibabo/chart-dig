package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/y_awano/chart-dig/internal/cache"
	"github.com/y_awano/chart-dig/internal/config"
	"github.com/y_awano/chart-dig/internal/handler"
	"github.com/y_awano/chart-dig/internal/service"
	"github.com/y_awano/chart-dig/pkg/stockapi"
)

func main() {
	cfg := config.Load()

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	app.Use(logger.New())
	app.Use(cors.New())

	cacheInstance := cache.NewCache(cache.MemoryCacheType)

	var stockClient stockapi.Client
	apiProvider := os.Getenv("API_PROVIDER")

	switch apiProvider {
	case "mock":
		log.Println("Using Mock API")
		stockClient = stockapi.NewMockClient()
	case "yahoo":
		log.Println("Using Yahoo Finance API")
		stockClient = stockapi.NewYahooFinanceClient()
	case "alphavantage":
		if apiKey := os.Getenv("ALPHAVANTAGE_API_KEY"); apiKey != "" {
			log.Println("Using Alpha Vantage API")
			stockClient = stockapi.NewAlphaVantageClient(apiKey)
		} else {
			log.Println("ALPHAVANTAGE_API_KEY not found, using mock client")
			stockClient = stockapi.NewMockClient()
		}
	default:
		if apiKey := os.Getenv("ALPHAVANTAGE_API_KEY"); apiKey != "" {
			log.Println("Using Alpha Vantage API (default)")
			stockClient = stockapi.NewAlphaVantageClient(apiKey)
		} else {
			log.Println("No API provider specified, using Yahoo Finance API")
			stockClient = stockapi.NewYahooFinanceClient()
		}
	}

	stockService := service.NewStockService(stockClient, cacheInstance, cfg)
	analysisService := service.NewAnalysisService(stockService, cacheInstance, cfg)
	favoriteService := service.NewFavoriteService()

	stockHandler := handler.NewStockHandler(stockService, analysisService)
	favoriteHandler := handler.NewFavoriteHandler(favoriteService)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendFile("./web/static/index.html")
	})

	app.Get("/api", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "株価チャート分析API",
			"version": "2.2.0",
			"endpoints": map[string]string{
				"current_price":         "GET /api/v1/stocks/{symbol}/current",
				"historical_data":       "GET /api/v1/stocks/{symbol}/historical?period={daily|weekly|monthly}",
				"chart_data":            "GET /api/v1/stocks/{symbol}/chart?period={daily|weekly|monthly}",
				"analysis":              "GET /api/v1/stocks/{symbol}/analysis?period={daily|weekly|monthly}",
				"multiple_stocks":       "GET /api/v1/stocks/multiple?symbols={symbol1,symbol2}&period={daily|weekly|monthly}",
				"favorites_list":        "GET /api/v1/favorites",
				"add_favorite":          "POST /api/v1/favorites",
				"remove_favorite":       "DELETE /api/v1/favorites/{symbol}",
				"update_favorite":       "PUT /api/v1/favorites/{symbol}",
				"check_favorite":        "GET /api/v1/favorites/{symbol}/check",
				"favorite_symbols":      "GET /api/v1/favorites/symbols",
				"import_favorites":      "POST /api/v1/favorites/import",
				"export_favorites":      "GET /api/v1/favorites/export",
				"all_groups":            "GET /api/v1/favorite-groups",
				"group_details":         "GET /api/v1/favorite-groups/{groupId}",
				"set_group_name":        "PUT /api/v1/favorite-groups/{groupId}/name",
				"clear_group":           "DELETE /api/v1/favorite-groups/{groupId}",
				"move_favorite":         "POST /api/v1/favorite-groups/{symbol}/move",
				"group_stats":           "GET /api/v1/favorite-groups/stats",
			},
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	stockHandler.RegisterRoutes(app)
	favoriteHandler.RegisterRoutes(app)

	app.Static("/static", "./web/static")

	port := ":" + cfg.Server.Port
	log.Printf("Server starting on port %s", port)
	log.Fatal(app.Listen(port))
}