package handlers

import (
	"strings"

	"repeater/cmd/keyboards"
	"repeater/cmd/services"
	"repeater/cmd/utils"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Commands(c *services.Chat, m *tg.Message) {
	c.State = utils.State{Profile: c.Profile}
	arg := strings.TrimSpace(m.CommandArguments())
	switch m.Command() {
	case "start", "help":
		c.Send("Добавьте язык /add_languages или выберите /set_language.\n"+services.AddHelp+"\n/cards — карточки и примеры дня\n/cards 10 — изменить количество (1–50)\n/train — викторина\n/remind — расписание\n/delete_word слово — удалить\nФото, текст для перевода, расшифровка голоса и слова дня отправляются в Qwen.", keyboards.CmdKeyboard())
	case "add_languages":
		c.Phase = "lang"
		c.Send("Какой язык изучаете? Например: английский.", nil)
	case "set_language":
		c.ChooseLanguage()
	case "translate":
		c.Phase = "translate"
		if arg == "" {
			c.Send(services.TranslateHelp, nil)
		} else {
			c.Add(&tg.Message{Text: arg})
		}
	case "remind":
		c.Schedule(arg)
	default:
		if !c.Ready() {
			return
		}
		switch m.Command() {
		case "add_word":
			if arg == "" {
				c.Send(services.AddHelp, nil)
			} else {
				c.Add(&tg.Message{Text: arg})
			}
		case "cards":
			c.OpenCards(arg)
		case "train":
			c.Train(arg)
		case "delete_word":
			c.Delete(arg)
		default:
			c.Send("Список команд: /help", nil)
		}
	}
}
