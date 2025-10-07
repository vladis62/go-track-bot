package model

import (
	"time"
)

type (
	TelegramChatID int64
)

type UserProfile struct {
	TelegramChatID TelegramChatID
	CreatedAt      time.Time
}
