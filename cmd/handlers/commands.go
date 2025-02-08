package handlers

import (
	"repeater/cmd/services"
	"repeater/cmd/utils"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Commands(bot *tgbotapi.BotAPI, update tgbotapi.Update, langs *utils.State) {
	switch update.Message.Command() {
	case "start":
		services.Start(bot, update, langs)
	case "add_languages":
		services.AddLanguages(bot, update, langs)
	case "set_language":
		services.SetLanguages(bot, update, langs)
	case "add_word":
		services.AddWord(bot, update, langs)
	case "train":
		services.SetTrain(bot, update, langs)
	case "delete_word":
		services.DeleteWord(bot, update, langs)
	}
}
