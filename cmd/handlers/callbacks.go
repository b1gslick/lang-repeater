package handlers

import (
	"fmt"
	"repeater/cmd/services"
	"repeater/cmd/utils"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Callbacks(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	cmd, taskId := utils.GetKeyValue(update.CallbackQuery.Data)
	fmt.Printf("call back%v", update.CallbackQuery.Message)
	fmt.Printf("!!!!!update is %v!!!!!\n", update.Message)
	switch cmd {
	case "quiz":
		services.Quiz(bot, update.CallbackQuery, state, taskId)
	}
}
