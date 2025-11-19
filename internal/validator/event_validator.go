package validator

import (
	"errors"
	"github.com/ilgazcolak/insider-case/internal/models"
	"time"
)

var (
	ErrMissingEventName = errors.New("event_name is required")
	ErrMissingUserID    = errors.New("user_id is required")
	ErrInvalidTimestamp = errors.New("timestamp must be a valid past unix time")
)

func ValidateEvent(e models.Event) error {
	if e.EventName == "" {
		return ErrMissingEventName
	}
	if e.UserID == "" {
		return ErrMissingUserID
	}
	
	now := time.Now().Unix()
	if e.Timestamp > now {
		return ErrInvalidTimestamp
	}
	
	return nil
}
