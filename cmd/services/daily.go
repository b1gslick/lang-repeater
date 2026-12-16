package services

import (
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"repeater/cmd/clients"
	"repeater/cmd/models"
	"repeater/pkg/repository"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const scheduleHelp = "Когда напоминать?\n09:30 — ежедневно по Москве (UTC+3)\n09:30 +5 — ежедневно в UTC+5\n4 — каждые 4 часа (1–168, в том числе ночью)\noff — отключить\nМожно сразу: /remind 09:30 +3"

func schedule(arg string, now time.Time, p *models.Profile) bool {
	if arg == "off" {
		p.Next = nil
		p.Hours = 0
		return true
	}
	args := strings.Fields(arg)
	if len(args) < 1 || len(args) > 2 {
		return false
	}
	if n, err := strconv.Atoi(args[0]); err == nil {
		if len(args) != 1 || n < 1 || n > 168 {
			return false
		}
		next := now.Add(time.Duration(n) * time.Hour)
		p.Next = &next
		p.Hours = n
		return true
	}
	at, err := time.Parse("15:04", args[0])
	if err != nil {
		return false
	}
	offset := 3
	if len(args) == 2 {
		offset, err = strconv.Atoi(args[1])
		if err != nil || offset < -12 || offset > 14 {
			return false
		}
	}
	local := now.In(zone(offset))
	next := time.Date(local.Year(), local.Month(), local.Day(), at.Hour(), at.Minute(), 0, 0, local.Location())
	if !next.After(now) {
		next = next.Add(24 * time.Hour)
	}
	p.Hours = 24
	p.Next = &next
	p.Offset = offset
	return true
}

func zone(offset int) *time.Location { return time.FixedZone("", offset*3600) }
func (c *Chat) Schedule(arg string) {
	if arg != "off" && !c.Ready() {
		return
	}
	p := c.Profile
	if !schedule(arg, time.Now(), &p) {
		c.Phase = "remind"
		text := scheduleHelp
		if p.Next != nil {
			text += "\nСледующее: " + p.Next.In(zone(p.Offset)).Format("02.01 15:04 -07:00")
		}
		c.Send(text, nil)
		return
	}
	if c.Failed(repository.DB.Model(&p).Select("Next", "Hours", "Offset").Updates(&p).Error) {
		return
	}
	c.Profile = p
	c.Phase = ""
	if p.Next == nil {
		c.Send("Напоминания выключены.", nil)
		return
	}
	c.Send(fmt.Sprintf("Напоминание каждые %d ч. Следующее: %s", p.Hours, p.Next.In(zone(p.Offset)).Format("02.01 15:04 -07:00")), nil)
}

func (c *Chat) Reminder(now time.Time) {
	if !c.Load() {
		return
	}
	p := c.Profile
	if p.Next == nil || p.Next.After(now) || p.Hours < 1 {
		return
	}
	step := time.Duration(p.Hours) * time.Hour
	next := p.Next.Add((now.Sub(*p.Next)/step + 1) * step)
	// Claim the slot only if the schedule hasn't changed. Skip missed slots after downtime.
	result := repository.DB.Model(&p).Where("next = ?", *p.Next).Update("next", next)
	if result.Error == nil && result.RowsAffected == 1 {
		c.Cards(true)
	}
}

func (c *Chat) today() string { return time.Now().In(zone(c.Profile.Offset)).Format(time.DateOnly) }

func (c *Chat) lesson() (models.Lesson, error) {
	var l models.Lesson
	err := repository.DB.Where("chat_id = ? AND lang = ? AND day = ?", c.ID, c.Profile.Lang, c.today()).Limit(1).Find(&l).Error
	return l, err
}

func (c *Chat) OpenCards(arg string) {
	if arg != "" {
		n, err := strconv.Atoi(arg)
		if err != nil || n < 1 || n > 50 {
			c.Send(fmt.Sprintf("Карточек в день: %d. Выберите количество или отправьте /cards и число от 1 до 50.", c.Profile.CardCount), buttons("3", "cards=3", "5", "cards=5", "10", "cards=10", "20", "cards=20", "50", "cards=50"))
			return
		}
		if c.Failed(repository.DB.Model(&c.Profile).Update("card_count", n).Error) {
			return
		}
		c.Send(fmt.Sprintf("Карточек в день: %d. Если слов меньше, покажу все.", n), nil)
	}
	c.Cards(false)
}

func (c *Chat) Cards(reminder bool) {
	l, err := c.lesson()
	if c.Failed(err) {
		return
	}
	if len(l.Cards) == 0 || l.CardCount != c.Profile.CardCount {
		var words []models.Message
		if c.Failed(repository.Words(c.Profile).Order("created_at, id").Find(&words).Error) {
			return
		}
		if len(words) == 0 {
			c.Send("Добавьте слова для карточек: /add_word", nil)
			return
		}
		day, _ := time.Parse(time.DateOnly, c.today())
		cards := rotate(words, int(day.Unix()/86400), c.Profile.CardCount, l.Cards)
		l = models.Lesson{ChatID: c.ID, Lang: c.Profile.Lang, Day: day.Format(time.DateOnly), Cards: cards, CardCount: c.Profile.CardCount}
		if c.Failed(repository.DB.Save(&l).Error) {
			return
		}
	} else if reminder && l.Examples != "" {
		c.Send("Пора повторить слова дня: "+l.Lang, buttons("Карточки", "cards", "Викторина", "quiz=5"))
		return
	}
	text, kb := card(l, 0, false)
	c.Send(text, kb)
	if l.Examples == "" {
		examples, err := clients.Examples(l.Lang, l.Cards)
		if err != nil {
			log.Print(err)
			c.Send("Примеры Qwen пока недоступны. Повторите /cards позже.", nil)
			return
		}
		l.Examples = examples
		if c.Failed(repository.DB.Model(&l).Where("day = ?", l.Day).Update("examples", examples).Error) {
			return
		}
	}
	c.Send("Примеры дня · "+l.Day+"\n"+l.Examples, nil)
}

func rotate(words []models.Message, day, count int, previous []models.Message) []models.Message {
	n := min(len(words), count)
	cards := previous[:min(len(previous), n)]
	if len(cards) == n {
		return cards
	}
	// Keep today's cards when extending the lesson, including sets that wrap around.
	start := day * n
	for i := 0; i < len(words) && len(cards) < n; i++ {
		w := words[(start+i)%len(words)]
		if !slices.ContainsFunc(previous, func(old models.Message) bool { return old.ID == w.ID }) {
			cards = append(cards, w)
		}
	}
	return cards
}

func card(l models.Lesson, i int, back bool) (string, tg.InlineKeyboardMarkup) {
	w := l.Cards[i]
	text := fmt.Sprintf("%s · %s · %d/%d\n\n%s", l.Lang, l.Day, i+1, len(l.Cards), w.Word)
	if !back {
		return text, buttons("Показать перевод", "flip="+w.ID.String(), "Количество", "cards=size")
	}
	text += "\n" + w.Translate
	if i+1 == len(l.Cards) {
		return text, buttons("Ещё раз", "cards", "Викторина", "quiz=5")
	}
	return text, buttons("Дальше →", "next="+w.ID.String())
}

// Two steps per saved word: first the prompt, then its translation.
func (c *Chat) Review(id int, arg string) {
	step, err := strconv.Atoi(arg)
	if err != nil || step < 0 || step >= 2*len(c.recent) || id != c.reviewID {
		c.Send("Быстрый повтор доступен для последнего добавления. Сохранённые слова остались в словарях: /set_language и /cards.", nil)
		return
	}
	i := step / 2
	w := c.recent[i]
	text := fmt.Sprintf("%s · %d/%d\n\n%s", w.Lang, i+1, len(c.recent), w.Word)
	label := "Показать перевод"
	next := step + 1
	if step%2 == 1 {
		text += "\n" + w.Translate
		label = "Дальше →"
		if next == 2*len(c.recent) {
			label = "Ещё раз"
			next = 0
		}
	}
	kb := buttons(label, "recent="+strconv.Itoa(next))
	c.Bot.Send(tg.NewEditMessageTextAndMarkup(c.ID, id, text, kb))
}

func (c *Chat) Flip(id int, key string, back bool) {
	l, err := c.lesson()
	if c.Failed(err) {
		return
	}
	for i, w := range l.Cards {
		if w.ID.String() != key {
			continue
		}
		if !back {
			i++
		}
		if i >= len(l.Cards) {
			break
		}
		text, kb := card(l, i, back)
		c.Bot.Send(tg.NewEditMessageTextAndMarkup(c.ID, id, text, kb))
		return
	}
	c.Send("Карточка устарела. Откройте /cards.", nil)
}
