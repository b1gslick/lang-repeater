package services

import (
	"fmt"
	"repeater/cmd/keyboards"
	"repeater/cmd/utils"
	"repeater/pkg/repository"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Start(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	state.Phase = utils.START
	text := "Hi, I'm repeater bot, you can add languages, and and word = translate, and then train it!"
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
	fmt.Printf("get all langs is %v\n", repository.GetAllLangs())
	state.Langs = repository.GetAllLangs()
	msg.ReplyMarkup = keyboards.CmdKeyboard()
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
}

func AddLanguages(bot *tgbotapi.BotAPI, update tgbotapi.Update, langs *utils.State) {
	langs.Phase = utils.LANG
}

func SetLanguages(bot *tgbotapi.BotAPI, update tgbotapi.Update, langs *utils.State) {
	langs.Phase = utils.SET
	text := "Pleas choose languages"
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
	msg.ReplyMarkup = keyboards.LangKeyboard(langs.Langs)
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
}

func SetMessageCallback(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	fmt.Printf("current lang is %s", state.Current)
	if len(state.Current) < 1 {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Languages not set")
		if _, err := bot.Send(msg); err != nil {
			panic(err)
		}
		state.Phase = utils.START
		return
	}
	text := "Word successfully added"

	err := repository.AddWord(update, state.Current)
	if err != nil {
		text = err.Error()
	}

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)

	msg.ReplyMarkup = keyboards.CmdKeyboard()
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
	state.Phase = utils.MESSAGE
}

func AddLanguagesCallback(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	lang := update.Message.Text
	state.Langs = append(state.Langs, lang)

	text := fmt.Sprintf("Languages %s successfully added", lang)

	err := repository.AddLanguages(lang)
	if err != nil {
		text = err.Error()
	}

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
}

func AddWord(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	state.Phase = utils.MESSAGE
}

func SetTrain(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	state.Phase = utils.TRAIN

	raw := strings.Split(update.Message.Text, " ")
	var btns []tgbotapi.InlineKeyboardButton

	times := []string{"5", "10", "20", "50"}

	if len(raw) > 1 {
		times[0] = raw[1]
	}

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Please choose how many words you want to train?")

	for _, word := range times {
		btn := tgbotapi.NewInlineKeyboardButtonData(word, fmt.Sprintf("quiz=%s", word))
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
	keyboard := tgbotapi.InlineKeyboardMarkup{InlineKeyboard: rows}
	msg.ReplyMarkup = keyboard
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
	state.Phase = utils.QUIZ
}

func Quiz(bot *tgbotapi.BotAPI, update *tgbotapi.CallbackQuery, state *utils.State, times string) {
	state.Phase = utils.QUIZ
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "notest")
	fmt.Printf("%s ", times)

	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
}

func Challenge(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	state.Phase = utils.CHALLENGE
	wordForLang, err := repository.GetAllWordsByLang(state.Current)
	if err != nil {
		panic(err)
	}
	for _, w := range wordForLang {
		fmt.Printf("word is %v", w)
	}
}
