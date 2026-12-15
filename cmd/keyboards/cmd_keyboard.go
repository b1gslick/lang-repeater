package keyboards

import (
	"fmt"
	"math/rand"
	"slices"

	"repeater/cmd/utils"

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
			tgbotapi.NewKeyboardButton("/add_word"), tgbotapi.NewKeyboardButton("/translate"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("/train"), tgbotapi.NewKeyboardButton("/cards"), tgbotapi.NewKeyboardButton("/remind"),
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

func QuizKeyboard(qz utils.QuizWord) tgbotapi.InlineKeyboardMarkup {
	var btns []tgbotapi.InlineKeyboardButton
	words := slices.Clone(qz.Variants)
	words = append(words, qz.Answer)
	rand.Shuffle(len(words), func(i, j int) { words[i], words[j] = words[j], words[i] })

	for i := 0; i < len(words); i++ {
		btn := tgbotapi.NewInlineKeyboardButtonData(words[i], fmt.Sprintf("answer=%d", i))
		btns = append(btns, btn)
	}

	var rows [][]tgbotapi.InlineKeyboardButton
	for i := 0; i < len(btns); i += 2 {
		if i < len(btns) && i+1 < len(btns) {
			row := tgbotapi.NewInlineKeyboardRow(btns[i], btns[i+1])
			rows = append(rows, row)
		} else if i < len(btns) {
			row := tgbotapi.NewInlineKeyboardRow(btns[i])
			rows = append(rows, row)
		}
	}
	return tgbotapi.InlineKeyboardMarkup{InlineKeyboard: rows}
}
