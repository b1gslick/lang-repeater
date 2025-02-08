package handlers

import (
	"repeater/cmd/services"
	"repeater/cmd/utils"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Messages(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	switch state.Phase {
	case "start":
		services.Start(bot, update, state)
	case "lang":
		services.AddLanguagesCallback(bot, update, state)
	case "set":
		services.SetLanguagesCallback(bot, update, state)
	default:
		services.SetMessageCallback(bot, update, state)
	}
}
