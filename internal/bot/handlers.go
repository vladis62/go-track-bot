package bot

import (
	"github.com/es-debug/backend-academy-2024-go-template/internal/commandErrors"
	"github.com/es-debug/backend-academy-2024-go-template/internal/model"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *Bot) UpdateRouter(upd tgbotapi.Update) {
	telegramChatID := model.TelegramChatID(upd.FromChat().ID)
	commandKey := model.CommandKey(upd.Message.Command())
	updLocal := &model.UpdateLocal{TelegramChatID: telegramChatID}
	if msg := upd.Message; msg != nil {
		if msg.IsCommand() {
			b.SendMessage(b.CommandsHandler(commandKey, updLocal))
		} else {
			b.SendMessage(b.MessageHandler(updLocal))
		}
	}
}

func (b *Bot) CommandsHandler(command model.CommandKey, updLocal *model.UpdateLocal) tgbotapi.Chattable {
	chain, ok := b.Flow[command]
	if !ok {
		return tgbotapi.NewMessage(int64(updLocal.TelegramChatID), commandErrors.ErrUnknownCommand.Error())
	}

	step := model.Step(0)

	action := chain[step]
	b.Repository.Command.Set(updLocal.TelegramChatID, command, step)
	return tgbotapi.NewMessage(int64(updLocal.TelegramChatID), action.Message)
}

func (b *Bot) MessageHandler(updLocal *model.UpdateLocal) tgbotapi.Chattable {
	command, step := b.Repository.Command.Get(updLocal.TelegramChatID)
	if command == "" {
		return tgbotapi.NewMessage(int64(updLocal.TelegramChatID), commandErrors.ErrUnknownMessage.Error())
	}
	chain, _ := b.Flow[command]
	step++
	action, exists := chain[step]
	if !exists {
		b.Repository.Command.Delete(updLocal.TelegramChatID)
		return tgbotapi.NewMessage(int64(updLocal.TelegramChatID), "Готово!")
	}
	if err := action.Handler(updLocal); err != nil {
		return tgbotapi.NewMessage(int64(updLocal.TelegramChatID), err.Error())
	}
	b.Repository.Command.Set(updLocal.TelegramChatID, command, step)
	return tgbotapi.NewMessage(int64(updLocal.TelegramChatID), action.Message)
}
