package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Server        string
	Port          string
	Token         string
	ChatID        int64
	RebbitMQAddr  string
	QueueName     string
	ConsumerCount int
	Sender        string
}

func NewConfig() (*Config, error) {
	var (
		cfg Config
		str string
		err error
	)
	godotenv.Load()
	cfg.Server = os.Getenv("SERVER")
	cfg.Port = os.Getenv("PORT")
	cfg.Token = os.Getenv("TOKEN")
	str = os.Getenv("CHATID")
	if str != "" {
		cfg.ChatID, err = strconv.ParseInt(str, 10, 64)
		if err != nil {
			return nil, err
		}
	}
	cfg.RebbitMQAddr = os.Getenv("REBBITMQADDR")
	cfg.QueueName = os.Getenv("QUEUENAME")
	str = os.Getenv("CONSUMERCOUNT")
	cfg.ConsumerCount, err = strconv.Atoi(str)
	if err != nil {
		return nil, err
	}
	cfg.Sender = os.Getenv("SENDER")
	if cfg.Sender != "CONSOLE" && cfg.Sender != "TELEGRAM" {
		cfg.Sender = "CONSOLE"
	}

	return &cfg, nil
}
