package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/ink-pwd/EventKeeper/internal/model"
	amqp "github.com/rabbitmq/amqp091-go"
)

/*
Принимаем новое событие и добавляем его в RebbitMQ на дальнейшую обработку.
Работает в данном случае как producer.
*/

type Handler struct {
	ch        *amqp.Channel
	queueName string
}

func NewHandler(ch *amqp.Channel, queueName string) *Handler {
	return &Handler{
		ch:        ch,
		queueName: queueName,
	}
}

func (h *Handler) HandlerEvent(w http.ResponseWriter, r *http.Request) {
	var (
		rawBody  []byte
		err      error
		event    model.Event
		purchase model.PurchaseData
		system   model.SystemData
		priority uint8
	)
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()
	rawBody, err = io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = json.Unmarshal(rawBody, &event)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	/*
		Проверяем корректность введенных данных и устанавливаем приоритет.
	*/
	switch event.Type {
	case "order":
		err = json.Unmarshal(event.Data, &purchase)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if purchase.UserID == 0 || purchase.UserName == "" || purchase.Amount == 0 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		priority = 1
	case "service":
		err = json.Unmarshal(event.Data, &system)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if system.Service == "" || system.Error == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		priority = 2
	default:
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	/*
		Добавляем событие в очередь на выполнение.
		Маршрутизация по умолчанию.
		Название нашей очереди.
		mandatory = false, что бы ничего не возвращать.
		immediate = false, что бы сообщение ждало consumer`а и не возвращалось назад.
		Передаем тело запроса json, устанавливаем приоритет, включаем DeliveryMode,
		что бы событие сохранилось даже при перезапуске.
	*/
	err = h.ch.Publish("", h.queueName, false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         rawBody,
		Priority:     priority,
		DeliveryMode: amqp.Persistent,
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
