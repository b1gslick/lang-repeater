package services

import (
	"fmt"
	"math/rand"
	"slices"
	"strconv"
	"strings"

	"repeater/cmd/keyboards"
	"repeater/cmd/models"
	"repeater/cmd/utils"
	"repeater/pkg/repository"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (c *Chat) Train(arg string) {
	if arg != "" {
		c.StartQuiz(arg)
		return
	}
	c.Send("Сколько слов повторить?", buttons("5", "quiz=5", "10", "quiz=10", "20", "quiz=20", "50", "quiz=50"))
}

func (c *Chat) StartQuiz(arg string) {
	n, err := strconv.Atoi(arg)
	if err != nil || n < 1 || n > 50 {
		c.Send("Введите /train и число от 1 до 50.", nil)
		return
	}
	var words []models.Message
	if c.Failed(repository.Words(c.Profile).Order("random()").Find(&words).Error) {
		return
	}
	c.Quiz = nil
	c.Correct = 0
	c.Wrong = nil
	for _, w := range words[:min(n, len(words))] {
		q := utils.QuizWord{Word: w.Word, Answer: w.Translate}
		for _, i := range rand.Perm(len(words)) {
			t := words[i].Translate
			if t != q.Answer && !slices.Contains(q.Variants, t) {
				q.Variants = append(q.Variants, t)
			}
			if len(q.Variants) == 3 {
				break
			}
		}
		if len(q.Variants) == 0 {
			break
		}
		c.Quiz = append(c.Quiz, q)
	}
	if len(c.Quiz) == 0 {
		c.Send("Для викторины нужны хотя бы два разных перевода. Пока попробуйте /cards.", nil)
		return
	}
	c.QuestionID = c.Send(c.Quiz[0].Word, keyboards.QuizKeyboard(c.Quiz[0]))
}

func (c *Chat) Answer(m *tg.Message, arg string) {
	if len(c.Quiz) == 0 || m.MessageID != c.QuestionID || m.ReplyMarkup == nil {
		return
	}
	q := c.Quiz[0]
	for _, row := range m.ReplyMarkup.InlineKeyboard {
		for _, btn := range row {
			if btn.CallbackData == nil || *btn.CallbackData != "answer="+arg {
				continue
			}
			if btn.Text == q.Answer {
				c.Correct++
			} else {
				c.Wrong = append(c.Wrong, q.Word+" — "+q.Answer)
			}
			c.Quiz = c.Quiz[1:]
			if len(c.Quiz) > 0 {
				c.QuestionID = c.Send(c.Quiz[0].Word, keyboards.QuizKeyboard(c.Quiz[0]))
				return
			}
			c.Send(fmt.Sprintf("Верно: %d из %d", c.Correct, c.Correct+len(c.Wrong)), nil)
			for len(c.Wrong) > 0 {
				n := min(8, len(c.Wrong))
				c.Send("Повторите:\n"+strings.Join(c.Wrong[:n], "\n"), nil)
				c.Wrong = c.Wrong[n:]
			}
			return
		}
	}
}
