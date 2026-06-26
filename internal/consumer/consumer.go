package consumer

import (
	"time"

	"github.com/ink-pwd/EventKeeper/internal/sender"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	ch        *amqp.Channel
	queueName string
	send      sender.Sender
}

func NewConsumer(ch *amqp.Channel, queueName string, send sender.Sender) *Consumer {
	return &Consumer{
		ch:        ch,
		queueName: queueName,
		send:      send,
	}
}

func (c *Consumer) Start() {
	var (
		err  error
		msgs <-chan amqp.Delivery
		msg  amqp.Delivery
	)

	for {
		/*
			Потребляем информацию из очереди rebbitmq.
			Передаем название очереди, уникальный id потребителя оставляем пустым.
			Auto-ack false - в ручную подтверждаем, что обработали сообщение.
			Exclusive false - что бы очередь была доступна не только этому consumer`у.
			No-local`false - получаем все сообщения.
			No-wait false - ждем подтверждение о существовании очереди на сервере.
			Дополнительные аргументы не нужны.
		*/
		msgs, err = c.ch.Consume(c.queueName, "", false, false, false, false, nil)

		/*
			Ошибка у нас может быть при потере соединения с rebbitmq.
			В таком случае ждем и повторяем.
		*/
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}
		/*
			Получаем события согласно приоритету.
			Отдаем их для отправки уведомления.
			Сигнализируем rebbitmq, что задача выполнена,
			либо, в случае ошибки, перезаписываем для повторной обработки.
		*/
		for msg = range msgs {
			err = c.send.Send(msg.Body)
			if err != nil {
				/*
					Отказываемся от этого события и возвращаем назад в очередь.
				*/
				msg.Nack(false, true)
				continue
			}
			/*
				Даем сигнал, что событие успешно выполнено
			*/
			msg.Ack(false)
		}
	}
}
