package services

import (
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"repeater/cmd/clients"
	"repeater/cmd/keyboards"
	"repeater/cmd/models"
	"repeater/cmd/utils"
	"repeater/pkg/repository"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Chat struct {
	Bot      *tg.BotAPI
	ID       int64
	recent   []models.Message
	reviewID int
	utils.State
}

const TranslateHelp = "Спросите «Как на греческом сказать привет?» или отправьте /translate греческий: привет. Перевод сразу сохранится в словаре этого языка."
const AddHelp = "Пришлите слово, фото или голосовое до 30 секунд. Без Qwen: слово=перевод.\n" + TranslateHelp

var translationQuestion = regexp.MustCompile(`(?i)^(?:как\s+|переведи(?:те)?\s+|скажи(?:те)?\s+)(?:.*\s)?(?:на\s+[а-яё]+(?:ом|ем|ий|ый)|по[- ]+[а-яё]+ки)(?:[^а-яё]|$)`)

func (c *Chat) Send(text string, markup any) int {
	msg := tg.NewMessage(c.ID, text)
	msg.ReplyMarkup = markup
	sent, err := c.Bot.Send(msg)
	if err != nil {
		log.Print("Telegram: send failed")
		return 0
	}
	return sent.MessageID
}

func (c *Chat) Failed(err error) bool {
	if err == nil {
		return false
	}
	c.Send("Не удалось обратиться к базе. Повторите позже.", nil)
	return true
}

func (c *Chat) Load() bool {
	var p models.Profile
	if c.Failed(repository.DB.Where("chat_id = ?", c.ID).Attrs(models.Profile{ChatID: c.ID, Offset: 3}).FirstOrCreate(&p).Error) {
		return false
	}
	c.Profile = p
	return true
}

func (c *Chat) Ready() bool {
	if c.Profile.Lang != "" {
		return true
	}
	c.Send("Сначала добавьте язык /add_languages или выберите /set_language.", keyboards.CmdKeyboard())
	return false
}

func (c *Chat) ChooseLanguage() {
	langs, err := repository.Languages(c.ID)
	if c.Failed(err) {
		return
	}
	if len(langs) == 0 {
		c.Send("Добавьте язык: /add_languages", nil)
		return
	}
	c.Phase = "set"
	c.Send("Выберите язык", keyboards.LangKeyboard(langs))
}

func (c *Chat) Language(lang string) {
	if !clients.Valid(lang, 40) {
		c.Send("Введите название языка (до 40 символов).", nil)
		return
	}
	if c.Phase == "set" {
		langs, err := repository.Languages(c.ID)
		if c.Failed(err) {
			return
		}
		if !slices.Contains(langs, lang) {
			c.Send("Выберите язык из списка.", nil)
			return
		}
	}
	if c.Failed(repository.SelectLanguage(&c.Profile, lang, c.Phase == "lang")) {
		return
	}
	c.Phase = ""
	c.Send("Выбран язык: "+lang+". "+AddHelp, keyboards.CmdKeyboard())
}

func (c *Chat) Delete(word string) {
	if word == "" {
		c.Send("/delete_word слово", nil)
		return
	}
	if !c.Failed(repository.DeleteWord(c.Profile, word)) {
		c.recent = nil
		c.Send("Слово удалено из текущего словаря.", nil)
	}
}

func buttons(labels ...string) tg.InlineKeyboardMarkup {
	var row []tg.InlineKeyboardButton
	for i := 0; i < len(labels); i += 2 {
		row = append(row, tg.NewInlineKeyboardButtonData(labels[i], labels[i+1]))
	}
	return tg.NewInlineKeyboardMarkup(row)
}

func (c *Chat) Add(m *tg.Message) {
	c.Pending = nil
	input := strings.TrimSpace(m.Text)
	explicit := c.Phase == "translate"
	c.Phase = ""
	if a, b, ok := strings.Cut(input, "="); ok && !explicit {
		if !c.Ready() {
			return
		}
		a, b = strings.TrimSpace(a), strings.TrimSpace(b)
		if !clients.Valid(a, 80) || !clients.Valid(b, 120) {
			c.Send("Укажите слово (до 80 символов) и перевод (до 120): слово=перевод", nil)
			return
		}
		c.save([]models.Message{{Lang: c.Profile.Lang, Word: a, Translate: b}})
		return
	}
	var file string
	switch {
	case len(m.Photo) > 0:
		file = m.Photo[len(m.Photo)-1].FileID
	case m.Document != nil && strings.HasPrefix(m.Document.MimeType, "image/"):
		file = m.Document.FileID
	case m.Voice != nil && m.Voice.Duration <= 30:
		file = m.Voice.FileID
	case input == "" || len(input) > 4000:
		c.Send(AddHelp, nil)
		return
	}
	if explicit && input == "" && m.Voice == nil {
		c.Send(TranslateHelp, nil)
		return
	}
	c.Send("Подбираю перевод…", nil)
	var photo []byte
	if file != "" {
		data, err := clients.Download(c.Bot, file)
		if err != nil {
			c.Send("Не удалось скачать файл. Лимит — 5 МБ.", nil)
			return
		}
		if m.Voice != nil {
			input, err = clients.Transcribe(data)
			if err != nil {
				c.Send("Не удалось распознать речь. Попробуйте ещё раз или пришлите текст.", nil)
				return
			}
		} else {
			photo = data
		}
	}
	question := explicit || translationQuestion.MatchString(input)
	if !question && !c.Ready() {
		return
	}
	langs, err := repository.Languages(c.ID)
	if c.Failed(err) {
		return
	}
	if question {
		word, err := clients.TranslateRequest(input, langs)
		if err != nil {
			if errors.Is(err, clients.ErrConfig) {
				c.Send(err.Error(), nil)
			} else {
				c.Send("Не удалось определить язык или перевод. "+TranslateHelp, nil)
			}
			return
		}
		c.save([]models.Message{word})
		return
	}
	words, err := clients.Recognize(c.Profile.Lang, langs, input, photo)
	if errors.Is(err, clients.ErrConfig) {
		c.Send("Qwen не настроен. Используйте слово=перевод.", nil)
		return
	}
	if err != nil {
		log.Print(err)
		c.Send("Не удалось подобрать перевод. Попробуйте ещё раз или отправьте слово=перевод.", nil)
		return
	}
	c.Pending = words
	c.Dictionaries = langs
	c.Existing = len(langs)
	for _, w := range words {
		if w.Lang != "" && !slices.Contains(c.Dictionaries, w.Lang) {
			c.Dictionaries = append(c.Dictionaries, w.Lang)
		}
	}
	text, kb := c.preview()
	c.PreviewID = c.Send(text, kb)
}

func (c *Chat) preview() (string, tg.InlineKeyboardMarkup) {
	text := "Проверьте переводы. Нажмите на язык под списком, чтобы сменить словарь. ＋ означает новый словарь."
	kb := tg.NewInlineKeyboardMarkup()
	for i, w := range c.Pending {
		translation := w.Translate
		if translation == "" {
			translation = "нужно выбрать язык"
		}
		text += fmt.Sprintf("\n%d. %s — %s", i+1, w.Word, translation)
		label := w.Lang
		if label == "" {
			label = "Выберите язык"
		} else if !slices.Contains(c.Dictionaries[:c.Existing], label) {
			label = "＋ " + label
		}
		kb.InlineKeyboard = append(kb.InlineKeyboard, tg.NewInlineKeyboardRow(tg.NewInlineKeyboardButtonData(fmt.Sprintf("%d. %s ↻", i+1, label), fmt.Sprintf("lang=%d", i))))
	}
	kb.InlineKeyboard = append(kb.InlineKeyboard, buttons("Добавить", "save=yes", "Отмена", "save=no").InlineKeyboard...)
	return text, kb
}

func (c *Chat) ChangeDictionary(id int, arg string) {
	i, err := strconv.Atoi(arg)
	if err != nil || id != c.PreviewID || i < 0 || i >= len(c.Pending) {
		return
	}
	w := &c.Pending[i]
	choices := c.Dictionaries
	if len(choices) == 0 || (len(choices) == 1 && w.Lang == choices[0]) {
		c.Send("Других словарей нет. Добавьте язык через /add_languages.", nil)
		return
	}
	old := *w
	w.Lang = choices[(slices.Index(choices, old.Lang)+1)%len(choices)]
	w.Translate, err = clients.Translate(w.Word, w.Lang)
	if err != nil {
		c.Send("Не удалось перевести с языка «"+w.Lang+"». Смените язык или пришлите слово заново.", nil)
	}
	text, kb := c.preview()
	if _, err := c.Bot.Send(tg.NewEditMessageTextAndMarkup(c.ID, id, text, kb)); err != nil {
		*w = old
	}
}

func (c *Chat) save(words []models.Message) bool {
	if c.Failed(repository.AddWords(c.Profile, words)) {
		return false
	}
	if c.Profile.Lang == "" {
		c.Profile.Lang = words[0].Lang
	}
	c.recent = words
	text := "Сохранено:"
	for _, w := range words {
		text += fmt.Sprintf("\n%s · %s — %s", w.Lang, w.Word, w.Translate)
	}
	c.reviewID = c.Send(text, buttons("Повторить сейчас", "recent=0"))
	return true
}

func (c *Chat) Confirm(id int, arg string) {
	if id != c.PreviewID || len(c.Pending) == 0 {
		c.Send("Предпросмотр устарел. Пришлите слова заново.", nil)
		return
	}
	if arg == "yes" {
		for _, w := range c.Pending {
			if w.Lang == "" || w.Translate == "" {
				c.Send("Выберите язык для слова «"+w.Word+"» под списком.", nil)
				return
			}
		}
		if !c.save(c.Pending) {
			return
		}
	} else {
		c.Send("Добавление отменено.", nil)
	}
	c.Pending = nil
}
