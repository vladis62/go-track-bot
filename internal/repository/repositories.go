package repository

import (
	"github.com/es-debug/backend-academy-2024-go-template/internal/service"
)

type Repository struct {
	Command *service.Commands
}

func Init() *Repository {
	return &Repository{
		Command: service.NewCommands(),
	}
}
