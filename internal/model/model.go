package model

import (
	"encoding/json"
	"time"
)

/*
Демонстрационные модели для событий.
Есть событие и его классическая структура.
А так же два варианта событий для демонстрации.
Первый - покупка, второй - ошибка на одном из микросервисов.
*/

type Event struct {
	EventID   string          `json:"event_id"`
	Source    string          `json:"source"`
	Type      string          `json:"type"`
	Severity  string          `json:"severity"`
	Timestamp time.Time       `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

type PurchaseData struct {
	UserID   int     `json:"user_id"`
	UserName string  `json:"user_name"`
	Amount   float64 `json:"amount"`
}

type SystemData struct {
	Service string `json:"service"`
	Error   string `json:"error"`
}
