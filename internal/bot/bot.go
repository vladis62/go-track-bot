package bot

import (
	"github.com/es-debug/backend-academy-2024-go-template/internal/config"
	"github.com/es-debug/backend-academy-2024-go-template/internal/model"
	"github.com/es-debug/backend-academy-2024-go-template/internal/repository"
	"github.com/es-debug/backend-academy-2024-go-template/internal/service"
	"net/http"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"go.uber.org/zap"
)

type Bot struct {
	API        *tgbotapi.BotAPI
	Config     *config.Config
	Logger     *zap.Logger
	Flow       model.Flow
	Service    *service.Service
	Repository *repository.Repository
}

func Init(config *config.Config, logger *zap.Logger, flow model.Flow, service *service.Service, repository *repository.Repository) *Bot {
	return &Bot{
		Config:     config,
		Logger:     logger,
		Flow:       flow,
		Service:    service,
		Repository: repository,
	}
}

func (b *Bot) Run() {
	botAPI, err := b.NewBotAPI()
	if err != nil {
		b.Logger.Fatal("failed create new bot api instance", zap.String("commandErrors", err.Error()))
	}
	b.API = botAPI

	if err := b.SetBotCommands(); err != nil {
		b.Logger.Fatal("failed set bot commands", zap.String("commandErrors", err.Error()))
	}
	var updates tgbotapi.UpdatesChannel

	switch b.Config.Bot.Mode {
	case "webhook":
		if err := b.SetWebhook(); err != nil {
			b.Logger.Fatal("failed set webhook", zap.String("commandErrors", err.Error()))
		}

		go b.StartWebhookServer()
		b.Logger.Info("http webhook server started")

		updates = b.API.ListenForWebhook("/" + b.API.Token)
	case "polling":
		// https://api.telegram.org/bot8396322568:AAEBT6d39RGCIfgss7vx9N_9OJBkZ7qoFgM/deleteWebhook
		u := tgbotapi.NewUpdate(0)
		u.Timeout = 60

		updates = b.API.GetUpdatesChan(u)
		b.Logger.Info("bot started in long polling mode")
	default:
		b.Logger.Fatal("unknown bot mode", zap.String("mode", b.Config.Bot.Mode))
	}

	for update := range updates {
		go b.UpdateRouter(update)
	}
}

func (b *Bot) NewBotAPI() (*tgbotapi.BotAPI, error) {
	botAPI, err := tgbotapi.NewBotAPI(b.Config.Bot.Token)
	if err != nil {
		return nil, err
	}
	b.Logger.Info("authorized success, bot api instance created", zap.String("account", botAPI.Self.UserName))
	return botAPI, nil
}

func (b *Bot) SetWebhook() error {
	webhook, err := tgbotapi.NewWebhook(b.Config.Bot.WebhookLink + b.API.Token)
	if err != nil {
		return err
	}
	_, err = b.API.Request(webhook)
	if err != nil {
		return err
	}
	info, err := b.API.GetWebhookInfo()
	if err != nil {
		return err
	}
	b.Logger.Info("webhook info", zap.Any("webhook", info))
	if info.LastErrorDate != 0 {
		return err
	}
	return nil
}

func (b *Bot) InitBotCommands() tgbotapi.SetMyCommandsConfig {
	commands := []model.CommandEntity{
		{
			Key:  model.StartCommand,
			Name: "start",
		},
		{
			Key:  model.HelpCommand,
			Name: "help",
		},
		{
			Key:  model.TrackCommand,
			Name: "track",
		},
		{
			Key:  model.UntrackCommand,
			Name: "untrack",
		},
		{
			Key:  model.ListCommand,
			Name: "list",
		},
	}
	tgCommands := make([]tgbotapi.BotCommand, 0, len(commands))
	for _, cmd := range commands {
		tgCommands = append(tgCommands, tgbotapi.BotCommand{
			Command:     "/" + string(cmd.Key),
			Description: cmd.Name,
		})
	}
	commandsConfig := tgbotapi.NewSetMyCommands(tgCommands...)
	return commandsConfig
}

func (b *Bot) SetBotCommands() error {
	commandsConfig := b.InitBotCommands()
	_, err := b.API.Request(commandsConfig)
	if err != nil {
		return err
	}
	return nil
}

func (b *Bot) StartWebhookServer() {
	if err := http.ListenAndServe(b.Config.Server.Host+b.Config.Server.Port, nil); err != nil {
		b.Logger.Fatal("failed start http server", zap.String("commandErrors", err.Error()))
	}
}

func (b *Bot) SendMessage(msg tgbotapi.Chattable) {
	_, err := b.API.Request(msg)
	if err != nil {
		b.Logger.Error("failed send message to bot", zap.String("commandErrors", err.Error()))
	}
}
