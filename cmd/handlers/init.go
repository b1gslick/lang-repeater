package handlers

import (
	"repeater/cmd/utils"
	"repeater/pkg/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Init(bot *tgbotapi.BotAPI) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)
	state := utils.State{}
	for update := range updates {
		if update.Message != nil {
			state.Langs = repository.GetAllLangs(update.Message.From.UserName)
		}
		if update.CallbackQuery != nil {
			Callbacks(bot, update, &state)
		} else if update.Message != nil {
			if update.Message.IsCommand() {
				Commands(bot, update, &state)
			} else {
				Messages(bot, update, &state)
			}
		} else {
			Messages(bot, update, &state)
		}
	}
}
