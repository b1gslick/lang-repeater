package handlers

import (
	"repeater/cmd/keyboards"
	"repeater/cmd/services"
	"repeater/cmd/utils"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Callbacks(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	cmd, taskId := utils.GetKeyValue(update.CallbackQuery.Data)
	switch cmd {
	case "quiz":
		services.Quiz(bot, update.CallbackQuery, state, taskId)
	case "startedQuiz":
		if taskId != "yes" {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Go to mode for add message")
			msg.ReplyMarkup = keyboards.CmdKeyboard()
			state.Phase = utils.MESSAGE
			if _, err := bot.Send(msg); err != nil {
				panic(err)
			}
			return
		}
		services.GoQuiz(bot, update.CallbackQuery, state)
	case "answer":
		if taskId != state.Result.CurrWord.Answer {
			state.Result.WrongWords = append(state.Result.WrongWords, state.Result.CurrWord)
		} else {
			state.Result.CorrectAnswer += 1
		}
		services.GoQuiz(bot, update.CallbackQuery, state)
	}
}
