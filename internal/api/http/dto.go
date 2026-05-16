package http

import "time"

type ShortenRequest struct {
	URL        string `json:"url" binding:"required"`
	CustomCode string `json:"custom_code,omitempty"`
}

type ShortenResponse struct {
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
	Original  string `json:"original_url"`
}

type AnalyticsResponse struct {
	ShortCode   string              `json:"short_code"`
	OriginalURL string              `json:"original_url"`
	TotalClicks int                 `json:"total_clicks"`
	Clicks      []ClickInfoResponse `json:"clicks"`
	ByDay       []DayStatResponse   `json:"by_day,omitempty"`
	ByMonth     []MonthStatResponse `json:"by_month,omitempty"`
	ByUserAgent []UserAgentResponse `json:"by_user_agent,omitempty"`
}

type ClickInfoResponse struct {
	UserAgent string    `json:"user_agent"`
	IP        string    `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
}

type DayStatResponse struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type MonthStatResponse struct {
	Month string `json:"month"`
	Count int    `json:"count"`
}

type UserAgentResponse struct {
	UserAgent string `json:"user_agent"`
	Count     int    `json:"count"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
