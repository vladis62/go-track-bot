package service

import (
	"github.com/es-debug/backend-academy-2024-go-template/internal/model"
	"net/http"
)

type Track struct {
	Client *http.Client
	Store  map[model.TelegramChatID]*model.Draft
	URLs   map[model.TelegramChatID]string
}

func NewTrack() *Track {
	return &Track{
		Client: http.DefaultClient,
		Store:  make(map[model.TelegramChatID]*model.Draft),
		URLs:   make(map[model.TelegramChatID]string),
	}
}

func (t *Track) Start(updLocal *model.UpdateLocal) error {
	t.Store[updLocal.TelegramChatID] = &model.Draft{Link: updLocal.Text}

	return nil
}

// Step 1: принимаем теги
func (t *Track) Tags(updLocal *model.UpdateLocal) error {
	//if d, ok := t.Store[updLocal.UserID]; ok {
	//	d.Tags = updLocal.Text
	//}
	//
	//msg := tgbotapi.NewMessage(updLocal.ChatID, "Настройте фильтры (опционально):")
	return nil
}

// Step 2: принимаем фильтры и отправляем всё разом
func (t *Track) Filters(updLocal *model.UpdateLocal) error {
	//d, ok := t.Store[updLocal.UserID]
	//if !ok {
	//	return tgbotapi.NewMessage(updLocal.ChatID, "Ошибка: не найден черновик трека"), nil
	//}
	//
	//d.Filters = updLocal.Text
	//
	//// готовим итоговый запрос
	//req := TrackRequest{
	//	UserID:  updLocal.UserID,
	//	Link:    d.Link,
	//	Tags:    d.Tags,
	//	Filters: d.Filters,
	//}
	//
	//if err := t.post("/track", req); err != nil {
	//	return nil, err
	//}
	//
	//// очищаем черновик
	//delete(t.Store, updLocal.UserID)
	//
	//msg := tgbotapi.NewMessage(
	//	updLocal.ChatID,
	//	fmt.Sprintf("Ссылка %s успешно добавлена в отслеживание ✅", d.Link),
	//)
	return nil
}

// POST helper
func (t *Track) post(path string, body any) error {
	//data, err := json.Marshal(body)
	//if err != nil {
	//	return err
	//}
	//
	//url := fmt.Sprintf("%s%s", t.APIBaseURL, path)
	//resp, err := t.Client.Post(url, "application/json", bytes.NewReader(data))
	//if err != nil {
	//	return err
	//}
	//defer resp.Body.Close()
	//
	//if resp.StatusCode >= 300 {
	//	return fmt.Errorf("http commandErrors: %s", resp.Status)
	//}
	return nil
}
