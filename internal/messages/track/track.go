package track

import "github.com/es-debug/backend-academy-2024-go-template/internal/model"

func EnterLink() model.Message {
	return model.Message{
		Text: "Введите ссылку для отслеживания:",
	}
}

func EnterTags() model.Message {
	return model.Message{
		Text: "Введите тэги (опционально):",
	}
}

func EnterFilters() model.Message {
	return model.Message{
		Text: "Настройте фильтры (опционально):",
	}
}
