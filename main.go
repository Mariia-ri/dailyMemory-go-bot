package main

import (
	"time"

	"gopkg.in/telebot.v3"
)

func main() {
	set := telebot.Settings{
		Token:  "8531743759:AAFfhmdxp_qOND6rw_H-CoZZ6JL6hdkyx7U",
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}

	b, _ := telebot.NewBot(set)

	b.Handle("/start", func(chat telebot.Context) error {
		return chat.Send("Hi dear user!")
	})

	b.Start()
}
