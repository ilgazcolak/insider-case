package models

type MetricsResponse struct {
	Channel     string `json:"channel"`
	Total       int64  `json:"total"`
	UniqueUsers int64  `json:"unique_users"`
}
