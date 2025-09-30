package model

type Draft struct {
	Link    string
	Tags    string
	Filters string
}

type TrackRequest struct {
	UserID  TelegramUserID `json:"user_id"`
	Link    string         `json:"link"`
	Tags    string         `json:"tags,omitempty"`
	Filters string         `json:"filters,omitempty"`
}
