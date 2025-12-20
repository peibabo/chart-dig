package model

import "time"

type StockData struct {
	Symbol      string    `json:"symbol"`
	Price       float64   `json:"price"`
	Volume      int64     `json:"volume"`
	Timestamp   time.Time `json:"timestamp"`
	CompanyName string    `json:"company_name,omitempty"`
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
	SupportLevels    []float64              `json:"support_levels"`
	ResistanceLevels []float64              `json:"resistance_levels"`
	Indicators       map[string]interface{} `json:"indicators"`
	Timestamp        time.Time              `json:"timestamp"`
}

type Favorite struct {
	Symbol      string    `json:"symbol"`
	CompanyName string    `json:"company_name,omitempty"`
	AddedAt     time.Time `json:"added_at"`
	Notes       string    `json:"notes,omitempty"`
	Group       int       `json:"group"` // 1-10のグループ番号
}

type FavoriteGroup struct {
	GroupID     int        `json:"group_id"`
	GroupName   string     `json:"group_name,omitempty"`
	Favorites   []Favorite `json:"favorites"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type FavoriteList struct {
	Groups    []FavoriteGroup `json:"groups"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// 後方互換性のための旧形式
type LegacyFavoriteList struct {
	Favorites []Favorite `json:"favorites"`
	UpdatedAt time.Time  `json:"updated_at"`
}