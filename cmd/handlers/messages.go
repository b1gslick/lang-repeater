package handlers

import (
	"strings"

	"repeater/cmd/services"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Messages(c *services.Chat, m *tg.Message) {
	switch c.Phase {
	case "lang", "set":
		c.Language(strings.TrimSpace(m.Text))
	case "remind":
		c.Schedule(strings.TrimSpace(m.Text))
	default:
		if c.Ready() {
			c.Add(m)
		}
	}
}
