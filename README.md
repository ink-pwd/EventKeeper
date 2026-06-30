# 🧠 EventKeeper

**EventKeeper** is an asynchronous event processing service written in **Go**.

The service accepts HTTP requests, places events into **RabbitMQ**, and processes them independently using background consumers. Processed events can be delivered to different notification backends, such as **Telegram** or the console.

The project demonstrates building a small event-driven microservice with a clean architecture and queue-based processing.

---

## 🚀 Features

* HTTP API for receiving events
* Asynchronous processing with RabbitMQ
* Configurable number of consumers
* Priority queue support
* Telegram notifications
* Console sender for development
* Docker Compose support
* Easy to extend with new notification providers

---

## 🏗 Architecture

```
HTTP Client
      │
      ▼
  POST /event
      │
      ▼
   RabbitMQ Queue
      │
      ▼
 Background Consumers
      │
      ▼
     Sender
   ├── Telegram
   └── Console
```

---

## 📦 Tech Stack

* Go
* RabbitMQ
* Docker
* Docker Compose
* Telegram Bot API

---

## ⚙️ Configuration

The application uses environment variables.

Example:

```env
SERVER=0.0.0.0
PORT=:8080

RABBITMQ_ADDR=amqp://admin:admin@rabbitmq:5672/

QUEUE_NAME=EventQueue

SENDER=TELEGRAM

BOT_TOKEN=YOUR_TOKEN
CHAT_ID=YOUR_CHAT_ID

CONSUMER_COUNT=4
```

---

## 🚀 Running

Clone the repository:

```bash
git clone https://github.com/ink-pwd/EventKeeper.git
cd EventKeeper
```

Start everything:

```bash
docker compose up -d
```

The project launches:

* EventKeeper
* RabbitMQ
* RabbitMQ Management UI

---

## 📬 API

### Create Event

```
POST /event
```

Example request:

```json
{
    "event_id": "",
    "source": "",
    "type": "",
    "severity": "",
    "timestamp": "",
    "data": {}
}
```

Order request:

```json
{
    ...
    "data": {
        "user_id": ,
        "user_name": "",
        "amount": 
    }
}
```

Service request:

```json
{
    ...
    "data": {
        "service": "",
        "error": ""
    }
}
```

After receiving the request:

1. The API validates the payload.
2. The event is published to RabbitMQ.
3. One of the consumers receives it.
4. The selected sender delivers the notification.

---

## 📁 Project Structure

```
cmd/
    api-server/

internal/
    config/
    consumer/
    handler/
    model/
    sender/

docker-compose.yml
dockerfile
go.mod
go.sum
```

---

## 🎯 Project Goals

This project was created to practice:

* asynchronous architecture
* RabbitMQ
* message queues
* concurrent processing
* clean project structure
* dependency separation through interfaces
* Docker deployment

---

## 🎥 Video Overview

[![Микросервис EventKeeper. Golang.](https://github.com/user-attachments/assets/b9fdfbd0-1dbc-4118-a54d-3b44b5192c9b)](https://youtu.be/qPx7dIKWwrs)

---

## 📄 License

This project is available for educational purposes and portfolio demonstration.
