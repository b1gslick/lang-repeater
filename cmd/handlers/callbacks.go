package handlers

import (
	"strings"

	"repeater/cmd/services"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Callbacks(c *services.Chat, q *tg.CallbackQuery) {
	cmd, arg, _ := strings.Cut(q.Data, "=")
	if !c.Ready() {
		return
	}
	switch cmd {
	case "lang":
		c.ChangeDictionary(q.Message.MessageID, arg)
	case "save":
		c.Confirm(q.Message.MessageID, arg)
	case "recent":
		c.Review(q.Message.MessageID, arg)
	case "cards":
		c.OpenCards(arg)
	case "flip", "next":
		c.Flip(q.Message.MessageID, arg, cmd == "flip")
	case "quiz":
		c.StartQuiz(arg)
	case "answer":
		c.Answer(q.Message, arg)
	}
}
