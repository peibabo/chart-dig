package stockapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/y_awano/chart-dig/internal/model"
)

type Client interface {
	GetCurrentPrice(symbol string) (*model.StockData, error)
	GetHistoricalData(symbol string, period string) ([]model.StockQuote, error)
}

type AlphaVantageClient struct {
	APIKey     string
	BaseURL    string
	httpClient *http.Client
}

func NewAlphaVantageClient(apiKey string) *AlphaVantageClient {
	return &AlphaVantageClient{
		APIKey:  apiKey,
		BaseURL: "https://www.alphavantage.co/query",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *AlphaVantageClient) GetCurrentPrice(symbol string) (*model.StockData, error) {
	url := fmt.Sprintf("%s?function=GLOBAL_QUOTE&symbol=%s&apikey=%s",
		c.BaseURL, symbol, c.APIKey)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	quote, ok := response["Global Quote"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid response format")
	}

	price, err := parseFloat(quote["05. price"])
	if err != nil {
		return nil, err
	}

	volume, err := parseInt64(quote["06. volume"])
	if err != nil {
		return nil, err
	}

	return &model.StockData{
		Symbol:    symbol,
		Price:     price,
		Volume:    volume,
		Timestamp: time.Now(),
	}, nil
}

func (c *AlphaVantageClient) GetHistoricalData(symbol string, period string) ([]model.StockQuote, error) {
	function := "TIME_SERIES_DAILY"
	if period == "weekly" {
		function = "TIME_SERIES_WEEKLY"
	} else if period == "monthly" {
		function = "TIME_SERIES_MONTHLY"
	}

	url := fmt.Sprintf("%s?function=%s&symbol=%s&apikey=%s",
		c.BaseURL, function, symbol, c.APIKey)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	var timeSeriesKey string
	switch function {
	case "TIME_SERIES_DAILY":
		timeSeriesKey = "Time Series (Daily)"
	case "TIME_SERIES_WEEKLY":
		timeSeriesKey = "Weekly Time Series"
	case "TIME_SERIES_MONTHLY":
		timeSeriesKey = "Monthly Time Series"
	}

	timeSeries, ok := response[timeSeriesKey].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid response format")
	}

	var quotes []model.StockQuote
	for date, data := range timeSeries {
		dataMap, ok := data.(map[string]interface{})
		if !ok {
			continue
		}

		open, _ := parseFloat(dataMap["1. open"])
		high, _ := parseFloat(dataMap["2. high"])
		low, _ := parseFloat(dataMap["3. low"])
		close, _ := parseFloat(dataMap["4. close"])
		volume, _ := parseInt64(dataMap["5. volume"])

		quotes = append(quotes, model.StockQuote{
			Symbol: symbol,
			Open:   open,
			High:   high,
			Low:    low,
			Close:  close,
			Volume: volume,
			Date:   date,
		})
	}

	return quotes, nil
}