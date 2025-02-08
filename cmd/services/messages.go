package services

import (
	"fmt"
	"math/rand"
	"repeater/cmd/keyboards"
	"repeater/cmd/utils"
	"repeater/pkg/repository"
	"slices"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Start(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	state.Phase = utils.START
	text := "Hi, I'm repeater bot!\n\nYou can add languages with /add_languages\n\nFor use languages choose /set_language command\n\nAdd word /add_word command with word=translate pattern\n\nTrain word with /train_word <number> command"
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
	state.Langs = repository.GetAllLangs(update.Message.Chat.UserName)
	msg.ReplyMarkup = keyboards.CmdKeyboard()
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
}

func AddLanguages(bot *tgbotapi.BotAPI, update tgbotapi.Update, langs *utils.State) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Please add a language")
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
	langs.Phase = utils.LANG
}

func SetLanguages(bot *tgbotapi.BotAPI, update tgbotapi.Update, langs *utils.State) {
	langs.Phase = utils.SET
	text := "Pleas choose languages"
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
	if (len(langs.Langs)) < 1 {
		msg = tgbotapi.NewMessage(update.Message.Chat.ID, "Can't set languages, list is empty")
		if _, err := bot.Send(msg); err != nil {
			panic(err)
		}
		langs.Phase = utils.MESSAGE
		return
	}
	msg.ReplyMarkup = keyboards.LangKeyboard(langs.Langs)
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
}

func SetLanguagesCallback(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	incomeMsg := update.Message.Text
	if slices.Contains(state.Langs, incomeMsg) {
		state.Current = incomeMsg
	}
	state.Phase = "message"
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Your choice is %s", incomeMsg))
	msg.ReplyMarkup = keyboards.CmdKeyboard()
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
}

func SetMessageCallback(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	if len(state.Current) < 1 {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Languages not set")
		if _, err := bot.Send(msg); err != nil {
			panic(err)
		}
		state.Phase = utils.START
		return
	}
	text := "Word successfully added"

	err := repository.AddWord(update, state.Current, update.Message.From.UserName)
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

	err := repository.AddLanguages(lang, update.Message.From.UserName)
	if err != nil {
		text = err.Error()
	}

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
}

func AddWord(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Add word with WORD=TRANSLATE pattern")
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
	state.Phase = utils.MESSAGE
}

func DeleteWord(bot *tgbotapi.BotAPI, update tgbotapi.Update, state *utils.State) {
	raw := strings.Split(update.Message.Text, " ")

	var msg tgbotapi.MessageConfig
	if len(raw) <= 1 {
		msg = tgbotapi.NewMessage(update.Message.Chat.ID, "For delete word write /delete_word <word>")
		if _, err := bot.Send(msg); err != nil {
			panic(err)
		}
		return
	}

	msg = tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Deleted word %s", raw[1]))
	err := repository.DeleteWord(raw[1], update.Message.Chat.UserName)
	if err != nil {
		msg = tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Can't delete word %s with error %v", raw[1], err))
	}

	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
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
	state.Phase = utils.QUIZ
	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
}

func Quiz(bot *tgbotapi.BotAPI, update *tgbotapi.CallbackQuery, state *utils.State, times string) {
	state.Phase = utils.QUIZ
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Start test with %v word", times))

	times_i, err := strconv.Atoi(times)
	if err != nil {
		panic(err)
	}

	quizWord := GetWordForQuiz(state.Current, times_i, update.Message.Chat.UserName)

	if len(quizWord) < times_i {
		msg = tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Not enough words for train %s times", times))
		if _, err := bot.Send(msg); err != nil {
			panic(err)
		}
		state.Phase = utils.MESSAGE
		return
	}

	state.Quizs = quizWord
	btnYes := tgbotapi.NewInlineKeyboardButtonData("Start?", "startedQuiz=yes")
	btnNo := tgbotapi.NewInlineKeyboardButtonData("No", "startedQuiz=no")

	var rows [][]tgbotapi.InlineKeyboardButton
	rows = append(rows, tgbotapi.NewInlineKeyboardRow(btnYes, btnNo))
	keyboard := tgbotapi.InlineKeyboardMarkup{InlineKeyboard: rows}
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
}

func GoQuiz(bot *tgbotapi.BotAPI, update *tgbotapi.CallbackQuery, state *utils.State) {
	if state.Result.CurrWord.Word == "" {
		state.Result.CurrentIndex = 0
	}
	var msg tgbotapi.MessageConfig
	if len(state.Quizs) <= state.Result.CurrentIndex {
		msg = finalMessage(update, &state.Result)

		state.Result = utils.Result{}

		state.Phase = utils.MESSAGE
		if _, err := bot.Send(msg); err != nil {
			panic(err)
		}
		return
	}
	forQuiz := state.Quizs[state.Result.CurrentIndex]
	state.Result.CurrentIndex += 1
	state.Result.CurrWord = forQuiz
	keyboard := keyboards.QuizKeyboard(forQuiz)
	msg = tgbotapi.NewMessage(update.Message.Chat.ID, forQuiz.Word)
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		panic(err)
	}
}

func finalMessage(update *tgbotapi.CallbackQuery, result *utils.Result) tgbotapi.MessageConfig {
	var unAnswered string
	for _, word := range result.WrongWords {
		unAnswered += fmt.Sprintf("\nWord: %s, Correct Answer is %s\n", word.Word, word.Answer)
	}
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Congrats! You finished quiz with correct word: %d\nWord with wrong answer: %s\n", result.CorrectAnswer, unAnswered))
	return msg
}

func GetWordForQuiz(lang string, number int, user string) []utils.QuizWord {
	var quizWord []utils.QuizWord
	wordForQuzi, err := repository.GetAllWordsByLang(lang, user)
	fmt.Printf("Here, len wordForQuzi %v", len(wordForQuzi))
	if err != nil {
		panic(err)
	}
	if len(wordForQuzi) < number {
		return []utils.QuizWord{}
	}
	rand.Shuffle(len(wordForQuzi), func(i, j int) { wordForQuzi[i], wordForQuzi[j] = wordForQuzi[j], wordForQuzi[i] })

	for i := 0; i < min(len(wordForQuzi), number); i++ {
		vars := []string{}
		for j := 0; j < 3; j++ {
			randId := rand.Intn(len(wordForQuzi))
			if wordForQuzi[randId].Translate == wordForQuzi[i].Translate {
				j--
				continue
			}
			vars = append(vars, wordForQuzi[randId].Translate)
		}

		qw := utils.QuizWord{
			Word:     wordForQuzi[i].Word,
			Answer:   wordForQuzi[i].Translate,
			Variants: vars,
		}
		quizWord = append(quizWord, qw)
	}
	return quizWord
}
