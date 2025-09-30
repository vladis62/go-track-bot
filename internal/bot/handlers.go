package bot

import (
	"fmt"
	commonanswers "github.com/es-debug/backend-academy-2024-go-template/internal/messages/common-answers"
	"github.com/es-debug/backend-academy-2024-go-template/internal/model"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"go.uber.org/zap"
)

func (b *Bot) UpdateRouter(upd tgbotapi.Update) {
	updLocal := model.DecodeToLocal(upd)
	if msg := upd.Message; msg != nil {
		if msg.IsCommand() {
			b.SendMessage(b.CommandsHandler(upd.Message.Command(), updLocal))
		} else {
			b.SendMessage(b.MessageHandler(upd))
		}
	}
	if cq := upd.CallbackQuery; cq != nil {
		fmt.Println(789)
		b.SendMessage(b.CallbacksHandler(updLocal))
	}
}

func (b *Bot) CommandsHandler(command string, updLocal *model.UpdateLocal) tgbotapi.Chattable {
	fmt.Println(command)
	/*
		your commands processing logic should be here
		return <message>
	*/
	return model.BuildBotMessage(int64(updLocal.TelegramChatID), commonanswers.UnknownCommand())
}

func (b *Bot) MessageHandler(upd tgbotapi.Update) tgbotapi.Chattable {
	updLocal := model.DecodeToLocal(upd)
	fmt.Println(456)
	/*
		your message processing logic should be here
		return <message>
	*/
	return model.BuildBotMessage(int64(updLocal.TelegramChatID), commonanswers.UnknownMessage())
}

func (b *Bot) CallbacksHandler(updLocal *model.UpdateLocal) tgbotapi.Chattable {
	cData := updLocal.CallbackData
	replyMessage, err := b.Flow.Handle(&cData, updLocal)
	if err != nil {
		b.Logger.Error("error", zap.String("reason", err.Error()))
		return model.BuildBotMessage(int64(updLocal.TelegramChatID), commonanswers.UnknownError())
	}
	return replyMessage
}
