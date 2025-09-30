package commonanswers

import "github.com/es-debug/backend-academy-2024-go-template/internal/model"

func UnknownCommand() model.Message {
	return model.Message{
		Text: "Sorry, I don't know such a command :(",
	}
}

func UnknownMessage() model.Message {
	return model.Message{
		Text: "Sorry, I didn't understand this message :(",
	}
}
