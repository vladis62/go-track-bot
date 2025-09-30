package commonanswers

import "github.com/es-debug/backend-academy-2024-go-template/internal/model"

func UnknownError() model.Message {
	return model.Message{
		Text: "Sorry something went wrong :(\nPlease try again later.",
	}
}
