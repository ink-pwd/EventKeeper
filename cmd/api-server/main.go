package main

import (
	"log"
	"net/http"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"github.com/ink-pwd/EventKeeper/internal/config"
	"github.com/ink-pwd/EventKeeper/internal/consumer"
	"github.com/ink-pwd/EventKeeper/internal/handler"
	"github.com/ink-pwd/EventKeeper/internal/sender"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	var (
		cfg    *config.Config
		mux    *http.ServeMux
		con    *amqp.Connection
		ch     *amqp.Channel
		handl  *handler.Handler
		send   sender.Sender
		bot    *tgbotapi.BotAPI
		consum *consumer.Consumer
		err    error
	)
	cfg, err = config.NewConfig()
	if err != nil {
		log.Fatalf("[FATAL] Upload config: %s", err.Error())
	}

	/*
		Подключаемся к контейнеру RebbitMQ.
	*/
	con, err = amqp.Dial(cfg.RebbitMQAddr)
	if err != nil {
		log.Fatalf("[FATAL] Connecting to RabbitMQ: %s", err.Error())
	}
	defer con.Close()

	/*
		Основной канал для работы с очередью.
	*/
	ch, err = con.Channel()
	if err != nil {
		log.Fatalf("[FATAL] Connecting to RabbitMQ channel: %s", err.Error())
	}
	defer ch.Close()

	/*
	   Настраиваем QoS.
	   Consumer не получит новое сообщение,
	   пока не подтвердит (Ack) обработку предыдущего.
	*/
	err = ch.Qos(1, 0, false)
	if err != nil {
		log.Fatalf("[FATAL] Settings RabbitMQ: %s", err.Error())
	}
	/*
		Создаем очередь или получаем ее, если она уже существует.
		durable = true - что бы очередь выжила после перезагрузки сервера.
		autodelete = false - удалять события нам не нужно.
		exclusive = false - так как события могут повторяться,
		допустим ошибки на других микросервисах.
		nowait = false - что бы видеть ошибки при создании очереди.
		max-priority 2 - так как у нас передаются заказы и проблемы на серверах.
		Уведомляем о проблемах на сервере приоритетно.
	*/
	_, err = ch.QueueDeclare(
		cfg.QueueName,
		true,
		false,
		false,
		false,
		amqp.Table{"x-max-priority": 2},
	)
	if err != nil {
		log.Fatalf("[FATAL] Retrieving a RabbitMQ queue: %s", err.Error())
	}

	log.Printf("[INFO] Successful connection to RabbitMQ")

	handl = handler.NewHandler(ch, cfg.QueueName)

	mux = http.NewServeMux()
	mux.HandleFunc("/event", handl.HandlerEvent)

	/*
		Запускаем sender'a
	*/
	switch cfg.Sender {
	case "CONSOLE":
		send = sender.NewConsoleSender("[CONSOLE]")
	case "TELEGRAM":
		bot, err = tgbotapi.NewBotAPI(cfg.Token)
		if err != nil {
			log.Fatalf("[FATAL] Connecting to the Telegram bot: %s", err.Error())
		}
		send = sender.NewTelegramSender(bot, cfg.ChatID)
	}
	/*
		Запускаем чтение событий из rebbitmq
	*/
	consum = consumer.NewConsumer(ch, cfg.QueueName, send)
	for i := range cfg.ConsumerCount {
		log.Printf("[INFO] Consumer %d started", i+1)
		go consum.Start()
	}

	log.Printf("[INFO] Server start on \"%s%s\"", cfg.Server, cfg.Port)
	err = http.ListenAndServe(cfg.Server+cfg.Port, mux)
	if err != nil {
		log.Fatalf("[FATAL] Server startup error: %s", err.Error())
	}
}
