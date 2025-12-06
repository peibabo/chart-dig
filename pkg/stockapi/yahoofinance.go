package stockapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/y_awano/chart-dig/internal/model"
)

type YahooFinanceClient struct {
	httpClient *http.Client
}

func NewYahooFinanceClient() *YahooFinanceClient {
	return &YahooFinanceClient{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type YahooQuoteResponse struct {
	Chart struct {
		Result []struct {
			Meta struct {
				Symbol             string  `json:"symbol"`
				RegularMarketPrice float64 `json:"regularMarketPrice"`
			} `json:"meta"`
			Timestamp []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Open   []float64 `json:"open"`
					High   []float64 `json:"high"`
					Low    []float64 `json:"low"`
					Close  []float64 `json:"close"`
					Volume []int64   `json:"volume"`
				} `json:"quote"`
				AdjClose []struct {
					AdjClose []float64 `json:"adjclose"`
				} `json:"adjclose"`
			} `json:"indicators"`
		} `json:"result"`
		Error interface{} `json:"error"`
	} `json:"chart"`
}

func (c *YahooFinanceClient) GetCurrentPrice(symbol string) (*model.StockData, error) {
	url := fmt.Sprintf("https://query2.finance.yahoo.com/v8/finance/chart/%s?interval=1d&range=1d", symbol)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for %s: %v", symbol, err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed for %s: %v", symbol, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed for %s with status %d", symbol, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response for %s: %v", symbol, err)
	}

	fmt.Printf("Yahoo API Response for %s: %s\n", symbol, string(body[:200])) // デバッグ用

	var response YahooQuoteResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse JSON for %s: %v", symbol, err)
	}

	if len(response.Chart.Result) == 0 {
		return nil, fmt.Errorf("no data found for symbol %s - response: %+v", symbol, response.Chart.Error)
	}

	result := response.Chart.Result[0]
	price := result.Meta.RegularMarketPrice

	// 最新の出来高を取得
	var volume int64
	if len(result.Indicators.Quote) > 0 && len(result.Indicators.Quote[0].Volume) > 0 {
		volumes := result.Indicators.Quote[0].Volume
		volume = volumes[len(volumes)-1]
	}

	return &model.StockData{
		Symbol:    symbol,
		Price:     price,
		Volume:    volume,
		Timestamp: time.Now(),
	}, nil
}

func (c *YahooFinanceClient) GetHistoricalData(symbol string, period string) ([]model.StockQuote, error) {
	// 期間の設定
	var interval, rangeParam string
	switch period {
	case "daily":
		interval = "1d"
		rangeParam = "3mo" // 3ヶ月分
	case "weekly":
		interval = "1wk"
		rangeParam = "1y"  // 1年分
	case "monthly":
		interval = "1mo"
		rangeParam = "2y"  // 2年分
	default:
		interval = "1d"
		rangeParam = "3mo"
	}

	url := fmt.Sprintf("https://query2.finance.yahoo.com/v8/finance/chart/%s?interval=%s&range=%s",
		symbol, interval, rangeParam)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for %s: %v", symbol, err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := c.httpClient.Do(req)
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

	var response YahooQuoteResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	if len(response.Chart.Result) == 0 {
		return nil, fmt.Errorf("no data found for symbol %s", symbol)
	}

	result := response.Chart.Result[0]
	timestamps := result.Timestamp

	if len(result.Indicators.Quote) == 0 {
		return nil, fmt.Errorf("no quote data found")
	}

	quote := result.Indicators.Quote[0]
	opens := quote.Open
	highs := quote.High
	lows := quote.Low
	closes := quote.Close
	volumes := quote.Volume

	var quotes []model.StockQuote
	for i := range timestamps {
		if i >= len(opens) || i >= len(highs) || i >= len(lows) || i >= len(closes) || i >= len(volumes) {
			continue
		}

		// nilチェック
		if opens[i] == 0 && highs[i] == 0 && lows[i] == 0 && closes[i] == 0 {
			continue
		}

		date := time.Unix(timestamps[i], 0).Format("2006-01-02")
		quotes = append(quotes, model.StockQuote{
			Symbol: symbol,
			Open:   opens[i],
			High:   highs[i],
			Low:    lows[i],
			Close:  closes[i],
			Volume: volumes[i],
			Date:   date,
		})
	}

	// 日付順にソート（古い順）
	return quotes, nil
}

func parseYahooFloat(value interface{}) (float64, error) {
	switch v := value.(type) {
	case float64:
		return v, nil
	case string:
		return strconv.ParseFloat(v, 64)
	case nil:
		return 0, nil
	default:
		return 0, fmt.Errorf("cannot parse float from %v", value)
	}
}

func parseYahooInt64(value interface{}) (int64, error) {
	switch v := value.(type) {
	case float64:
		return int64(v), nil
	case int64:
		return v, nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	case nil:
		return 0, nil
	default:
		return 0, fmt.Errorf("cannot parse int64 from %v", value)
	}
}