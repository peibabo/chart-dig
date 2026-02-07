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
				ShortName          string  `json:"shortName"`
				LongName           string  `json:"longName"`
				QuoteType          string  `json:"quoteType"`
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

	// 会社名を取得（shortName を優先、なければ longName）
	var companyName string
	if result.Meta.ShortName != "" {
		companyName = result.Meta.ShortName
	} else if result.Meta.LongName != "" {
		companyName = result.Meta.LongName
	}

	return &model.StockData{
		Symbol:      symbol,
		Price:       price,
		Volume:      volume,
		Timestamp:   time.Now(),
		CompanyName: companyName,
	}, nil
}

func (c *YahooFinanceClient) GetHistoricalData(symbol string, period string) ([]model.StockQuote, error) {
	// 期間の設定
	var interval, rangeParam string
	switch period {
	case "1d":
		interval = "5m"   // 5分間隔
		rangeParam = "1d" // 1日
	case "5d":
		interval = "1h"   // 1時間間隔（9:00-15:00の時間単位データ）
		rangeParam = "5d" // 5日
	case "1mo":
		interval = "1d"   // 日次
		rangeParam = "1mo" // 1ヶ月
	case "6mo":
		interval = "1d"   // 日次
		rangeParam = "6mo" // 6ヶ月
	case "ytd":
		interval = "1d"   // 日次
		rangeParam = "ytd" // 年初来
	case "1y":
		interval = "1wk"  // 週次
		rangeParam = "1y" // 1年
	case "5y":
		interval = "1wk"  // 週次
		rangeParam = "5y" // 5年
	case "max":
		interval = "1wk"  // 週次
		rangeParam = "max" // 最大期間
	default:
		interval = "1d"
		rangeParam = "1mo"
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

		timestamp := time.Unix(timestamps[i], 0)
		var date string
		if period == "1d" || period == "5d" {
			// 短期間の場合は時間まで含める
			date = timestamp.Format("2006-01-02 15:04")
		} else {
			// 長期間の場合は日付のみ
			date = timestamp.Format("2006-01-02")
		}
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