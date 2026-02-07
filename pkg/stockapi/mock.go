package stockapi

import (
	"math/rand"
	"strings"
	"time"

	"github.com/y_awano/chart-dig/internal/model"
)

type MockClient struct{}

func NewMockClient() *MockClient {
	return &MockClient{}
}

func (c *MockClient) GetCurrentPrice(symbol string) (*model.StockData, error) {
	basePrice := getBasePriceForSymbol(symbol)
	variation := (rand.Float64() - 0.5) * basePrice * 0.1 // 10%の変動
	price := basePrice + variation

	return &model.StockData{
		Symbol:    symbol,
		Price:     price,
		Volume:    int64(rand.Intn(10000000)) + 100000,
		Timestamp: time.Now(),
	}, nil
}

func getBasePriceForSymbol(symbol string) float64 {
	// 東証銘柄（.T付き）の場合は円建て価格
	if strings.HasSuffix(symbol, ".T") {
		stockCode := strings.TrimSuffix(symbol, ".T")
		switch stockCode {
		case "7203": // トヨタ
			return 2800.0
		case "6758": // ソニー
			return 12000.0
		case "7974": // 任天堂
			return 7500.0
		case "9984": // ソフトバンクグループ
			return 6800.0
		case "4519": // 中外製薬
			return 4200.0
		case "6367": // ダイキン工業
			return 25000.0
		case "8031": // 三井物産
			return 4500.0
		case "4568": // 第一三共
			return 4800.0
		case "9434": // ソフトバンク
			return 1450.0
		case "6954": // ファナック
			return 35000.0
		default:
			// その他の東証銘柄
			return rand.Float64()*10000 + 1000
		}
	}

	// 米国株
	switch symbol {
	case "AAPL":
		return 190.0
	case "GOOGL":
		return 140.0
	case "MSFT":
		return 380.0
	case "AMZN":
		return 150.0
	case "TSLA":
		return 240.0
	case "META":
		return 320.0
	case "NFLX":
		return 480.0
	case "NVDA":
		return 850.0
	case "CRM":
		return 280.0
	case "ORCL":
		return 120.0
	default:
		return rand.Float64()*200 + 50
	}
}

func (c *MockClient) GetHistoricalData(symbol string, period string) ([]model.StockQuote, error) {
	basePrice := getBasePriceForSymbol(symbol)

	var quotes []model.StockQuote
	now := time.Now()

	// 期間に応じてデータ数を調整
	var dataPoints int
	var timeUnit string
	switch period {
	case "1d":
		dataPoints = 1    // 1日分
		timeUnit = "days"
	case "5d":
		dataPoints = 5    // 5日分
		timeUnit = "days"
	case "1mo":
		dataPoints = 30   // 1ヶ月分
		timeUnit = "days"
	case "6mo":
		dataPoints = 180  // 6ヶ月分
		timeUnit = "days"
	case "ytd":
		dataPoints = 252  // 年初来（営業日ベース）
		timeUnit = "days"
	case "1y":
		dataPoints = 52   // 1年分（週次）
		timeUnit = "weeks"
	case "5y":
		dataPoints = 260  // 5年分（週次）
		timeUnit = "weeks"
	case "max":
		dataPoints = 120  // 10年分（月次）
		timeUnit = "months"
	default:
		dataPoints = 30   // デフォルト1ヶ月分
		timeUnit = "days"
	}

	for i := dataPoints - 1; i >= 0; i-- {
		var date time.Time
		switch timeUnit {
		case "months":
			date = now.AddDate(0, -i, 0)
		case "weeks":
			date = now.AddDate(0, 0, -i*7)
		default: // days
			date = now.AddDate(0, 0, -i)
		}

		variation := (rand.Float64() - 0.5) * 20
		open := basePrice + variation

		variation = (rand.Float64() - 0.5) * 10
		high := open + rand.Float64()*10

		variation = (rand.Float64() - 0.5) * 10
		low := open - rand.Float64()*10

		variation = (rand.Float64() - 0.5) * 15
		close := open + variation

		quotes = append(quotes, model.StockQuote{
			Symbol: symbol,
			Open:   open,
			High:   high,
			Low:    low,
			Close:  close,
			Volume: int64(rand.Intn(1000000)) + 100000,
			Date:   date.Format("2006-01-02"),
		})

		basePrice = close
	}

	return quotes, nil
}