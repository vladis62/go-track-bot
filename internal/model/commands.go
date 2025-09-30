package model

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

type (
	CommandKey    string
	CommandEntity struct {
		Key  CommandKey
		Name string
	}
	BotCommands struct {
		Config   tgbotapi.SetMyCommandsConfig
		Commands map[CommandKey]CommandEntity
	}
)

const (
	StartCommand   = CommandKey("start")
	ProfileCommand = CommandKey("profile")
	HelpCommand    = CommandKey("help")
	TrackCommand   = CommandKey("track")
	UntrackCommand = CommandKey("untrack")
	ListCommand    = CommandKey("list")
)
