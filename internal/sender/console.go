package sender

import (
	"encoding/json"
	"log"

	"github.com/ink-pwd/EventKeeper/internal/model"
)

type ConsoleSender struct {
	prefix string
}

func NewConsoleSender(prefix string) *ConsoleSender {
	return &ConsoleSender{
		prefix: prefix,
	}
}

func (c *ConsoleSender) Send(msg []byte) error {
	var event model.Event
	if err := json.Unmarshal(msg, &event); err != nil {
		return err
	}
	log.Printf(c.prefix+" %s", event)
	return nil
}
