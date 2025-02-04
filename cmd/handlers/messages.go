package handlers

import (
	"fmt"
	"repeater/cmd/services"
	"repeater/cmd/utils"
	"slices"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Messages(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	msg := update.Message.Text

	fmt.Printf("\n!!!!!!%v\n", state.Phase)
	switch state.Phase {
	case "start":
		services.Start(bot, update, state)
	case "lang":
		services.AddLanguagesCallback(bot, update, state)
	case "set":
		if slices.Contains(state.Langs, msg) {
			state.Current = msg
		}
		state.Phase = "message"
	default:
		services.SetMessageCallback(bot, update, state)
	}
}
