package models

import (
	"encoding/json"
	"github.com/lib/pq"
)

type Event struct {
	ID         int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	EventName  string          `gorm:"column:event_name;type:varchar(100);not null" json:"event_name"`
	Channel    string          `gorm:"column:channel;type:varchar(50)" json:"channel"`
	CampaignID string          `gorm:"column:campaign_id;type:varchar(100)" json:"campaign_id"`
	UserID     string          `gorm:"column:user_id;type:varchar(100);not null" json:"user_id"`
	Timestamp  int64           `gorm:"column:timestamp;not null" json:"timestamp"`
	Tags       pq.StringArray  `gorm:"column:tags;type:text[]" json:"tags"`
	Metadata   json.RawMessage `gorm:"column:metadata" json:"metadata"`
}
