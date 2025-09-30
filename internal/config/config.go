package config

import (
	"github.com/es-debug/backend-academy-2024-go-template/internal/database"
	"os"

	"gopkg.in/yaml.v3"
)

type Server struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

type Bot struct {
	Token       string `yaml:"token"`
	WebhookLink string `yaml:"webhookLink"`
	Mode        string `yaml:"mode"`
}

type Config struct {
	Server   Server          `yaml:"server"`
	Bot      Bot             `yaml:"bot"`
	Database database.Config `yaml:"database"`
}

func GetConfiguration(configPath string, cfg interface{}) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	err = yaml.Unmarshal(data, cfg)
	if err != nil {
		return err
	}

	return nil
}
