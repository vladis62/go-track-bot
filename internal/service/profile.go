package service

import (
	"github.com/es-debug/backend-academy-2024-go-template/internal/model"
	"github.com/es-debug/backend-academy-2024-go-template/internal/repository"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Profile struct {
	Profile *repository.Profile
}

func (p *Profile) Create(updLocal *model.UpdateLocal) (tgbotapi.Chattable, error) {
	return nil, nil
}
