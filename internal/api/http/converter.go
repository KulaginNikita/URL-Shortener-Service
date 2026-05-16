package http

import (
	"fmt"

	"github.com/KulaginNikita/url-shortener/internal/domain"
)

func toShortenResponse(link *domain.Link, baseURL string) ShortenResponse {
	if link == nil {
		return ShortenResponse{}
	}

	return ShortenResponse{
		ShortCode: link.ShortCode,
		ShortURL:  fmt.Sprintf("%s/s/%s", baseURL, link.ShortCode),
		Original:  link.OriginalURL,
	}
}

func toAnalyticsResponse(analytics *domain.Analytics) AnalyticsResponse {
	if analytics == nil {
		return AnalyticsResponse{}
	}

	return AnalyticsResponse{
		ShortCode:   analytics.ShortCode,
		OriginalURL: analytics.OriginalURL,
		TotalClicks: analytics.TotalClicks,
		Clicks:      toClickInfoResponses(analytics.Clicks),
		ByDay:       toDayStatResponses(analytics.ByDay),
		ByMonth:     toMonthStatResponses(analytics.ByMonth),
		ByUserAgent: toUserAgentResponses(analytics.ByUserAgent),
	}
}

func toClickInfoResponses(items []domain.ClickInfo) []ClickInfoResponse {
	responses := make([]ClickInfoResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, ClickInfoResponse{
			UserAgent: item.UserAgent,
			IP:        item.IP,
			CreatedAt: item.CreatedAt,
		})
	}
	return responses
}

func toDayStatResponses(items []domain.DayStat) []DayStatResponse {
	responses := make([]DayStatResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, DayStatResponse{
			Date:  item.Date,
			Count: item.Count,
		})
	}
	return responses
}

func toMonthStatResponses(items []domain.MonthStat) []MonthStatResponse {
	responses := make([]MonthStatResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, MonthStatResponse{
			Month: item.Month,
			Count: item.Count,
		})
	}
	return responses
}

func toUserAgentResponses(items []domain.UserAgentStat) []UserAgentResponse {
	responses := make([]UserAgentResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, UserAgentResponse{
			UserAgent: item.UserAgent,
			Count:     item.Count,
		})
	}
	return responses
}
