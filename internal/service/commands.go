package service

import "github.com/es-debug/backend-academy-2024-go-template/internal/model"

type CommandState struct {
	Command model.CommandKey
	Step    model.Step
}

type Commands struct {
	States map[model.TelegramChatID]CommandState
}

func NewCommands() *Commands {
	return &Commands{
		States: make(map[model.TelegramChatID]CommandState),
	}
}

func (c *Commands) Get(chatID model.TelegramChatID) (model.CommandKey, model.Step) {
	state, ok := c.States[chatID]
	if !ok {
		return "", 0
	}
	return state.Command, state.Step
}

func (c *Commands) Set(chatID model.TelegramChatID, command model.CommandKey, step model.Step) {
	c.States[chatID] = CommandState{
		Command: command,
		Step:    step,
	}
}

func (c *Commands) Delete(chatID model.TelegramChatID) {
	delete(c.States, chatID)
}
