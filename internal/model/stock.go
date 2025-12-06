package model

import "time"

type StockData struct {
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`
	Volume    int64     `json:"volume"`
	Timestamp time.Time `json:"timestamp"`
}

type StockQuote struct {
	Symbol string  `json:"symbol"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
	Date   string  `json:"date"`
}

type ChartData struct {
	Symbol          string                `json:"symbol"`
	Period          string                `json:"period"`
	Data            []StockQuote          `json:"data"`
	MovingAverages  map[string][]float64  `json:"moving_averages,omitempty"`
}

type AnalysisResult struct {
	Symbol           string                 `json:"symbol"`
	Trend            string                 `json:"trend"`
	SupportLevels    []float64              `json:"support_levels"`
	ResistanceLevels []float64              `json:"resistance_levels"`
	Indicators       map[string]interface{} `json:"indicators"`
	Timestamp        time.Time              `json:"timestamp"`
}