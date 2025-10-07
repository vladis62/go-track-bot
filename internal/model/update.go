package model

// a local object with the necessary data to work on updates coming from Telegram
type UpdateLocal struct {
	TelegramChatID TelegramChatID
	Text           string
}
