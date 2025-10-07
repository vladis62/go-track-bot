package model

type Draft struct {
	Link    string
	Tags    string
	Filters string
}

type TrackRequest struct {
	ChatID  TelegramChatID `json:"chat_id"`
	Link    string         `json:"link"`
	Tags    string         `json:"tags,omitempty"`
	Filters string         `json:"filters,omitempty"`
}
