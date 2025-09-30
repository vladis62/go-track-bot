package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/es-debug/backend-academy-2024-go-template/internal/model"
	"net/http"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Track struct {
	Client *http.Client
	Store  map[model.TelegramUserID]*model.Draft
	URLs   map[model.TelegramUserID]string
}

func NewTrack() *Track {
	return &Track{
		Client: http.DefaultClient,
		Store:  make(map[model.TelegramUserID]*model.Draft),
		URLs:   make(map[model.TelegramUserID]string),
	}
}

func (t *Track) Start(updLocal *model.UpdateLocal) (tgbotapi.Chattable, error) {
	t.Store[updLocal.TelegramUserID] = &model.Draft{Link: updLocal.Text}

	msg := tgbotapi.NewMessage(updLocal.ChatID, "Введите тэги (опционально):")
	return msg, nil
}

// Step 1: принимаем теги
func (t *Track) Tags(updLocal *model.UpdateLocal) (tgbotapi.Chattable, error) {
	if d, ok := t.Store[updLocal.UserID]; ok {
		d.Tags = updLocal.Text
	}

	msg := tgbotapi.NewMessage(updLocal.ChatID, "Настройте фильтры (опционально):")
	return msg, nil
}

// Step 2: принимаем фильтры и отправляем всё разом
func (t *Track) Filters(updLocal *model.UpdateLocal) (tgbotapi.Chattable, error) {
	d, ok := t.Store[updLocal.UserID]
	if !ok {
		return tgbotapi.NewMessage(updLocal.ChatID, "Ошибка: не найден черновик трека"), nil
	}

	d.Filters = updLocal.Text

	// готовим итоговый запрос
	req := TrackRequest{
		UserID:  updLocal.UserID,
		Link:    d.Link,
		Tags:    d.Tags,
		Filters: d.Filters,
	}

	if err := t.post("/track", req); err != nil {
		return nil, err
	}

	// очищаем черновик
	delete(t.Store, updLocal.UserID)

	msg := tgbotapi.NewMessage(
		updLocal.ChatID,
		fmt.Sprintf("Ссылка %s успешно добавлена в отслеживание ✅", d.Link),
	)
	return msg, nil
}

// POST helper
func (t *Track) post(path string, body any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s%s", t.APIBaseURL, path)
	resp, err := t.Client.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("http error: %s", resp.Status)
	}
	return nil
}
