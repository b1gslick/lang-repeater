package keyboards

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func CmdKeyboard() tgbotapi.ReplyKeyboardMarkup {
	cmdKeyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("/add_languages"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("/set_language"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("/add_word"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("/train"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("/challenge"),
		),
	)
	return cmdKeyboard
}

func LangKeyboard(langs []string) tgbotapi.ReplyKeyboardMarkup {
	var buttonRows []tgbotapi.KeyboardButton
	for _, lang := range langs {
		buttonRows = append(buttonRows, tgbotapi.NewKeyboardButton(lang))
	}
	keys := tgbotapi.NewReplyKeyboard(buttonRows)
	return keys
}
