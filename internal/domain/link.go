package domain

import "time"

type Link struct {
	ID          int64
	ShortCode   string
	OriginalURL string
	CreatedAt   time.Time
}

type Click struct {
	ID        int64
	LinkID    int64
	UserAgent string
	IP        string
	CreatedAt time.Time
}

type Analytics struct {
	ShortCode   string
	OriginalURL string
	TotalClicks int
	Clicks      []ClickInfo
	ByDay       []DayStat
	ByMonth     []MonthStat
	ByUserAgent []UserAgentStat
}

type ClickInfo struct {
	UserAgent string
	IP        string
	CreatedAt time.Time
}

type DayStat struct {
	Date  string
	Count int
}

type MonthStat struct {
	Month string
	Count int
}

type UserAgentStat struct {
	UserAgent string
	Count     int
}
