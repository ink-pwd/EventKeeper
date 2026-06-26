package sender

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

type TelegramSender struct {
	bot    *tgbotapi.BotAPI
	chatID int64
}

func NewTelegramSender(bot *tgbotapi.BotAPI, chatID int64) *TelegramSender {
	return &TelegramSender{
		bot:    bot,
		chatID: chatID,
	}
}

func (t *TelegramSender) Send(msg []byte) error {
	var (
		msgTelegram tgbotapi.MessageConfig
		err         error
	)
	msgTelegram = tgbotapi.NewMessage(t.chatID, string(msg))
	msgTelegram.ParseMode = "HTML"
	_, err = t.bot.Send(msgTelegram)
	return err
}
