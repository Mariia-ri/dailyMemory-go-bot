package main

import (
	"os"

	"github.com/joho/godotenv"

	"time"

	"gopkg.in/telebot.v3"
)

func main() {

	godotenv.Load()
	token := os.Getenv("BOT_TOKEN")

	set := telebot.Settings{
		Token:  token,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}

	b, _ := telebot.NewBot(set)

	b.Handle("/start", func(chat telebot.Context) error {
		return chat.Send("Hi dear user!")
	})

	b.Start()
}
