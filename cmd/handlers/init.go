package handlers

import (
	"time"

	"repeater/cmd/models"
	"repeater/cmd/services"
	"repeater/pkg/repository"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Init(bot *tg.BotAPI) {
	u := tg.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	// Serialize callbacks and reminders for each chat, without blocking all chats on Qwen.
	var queues [8]chan func()
	for i := range queues {
		q := make(chan func(), 32)
		queues[i] = q
		go func() {
			for job := range q {
				job()
			}
		}()
	}
	sessions := map[int64]*services.Chat{}
	dispatch := func(id int64, job func(*services.Chat)) {
		c := sessions[id]
		if c == nil {
			c = &services.Chat{Bot: bot, ID: id}
			sessions[id] = c
		}
		queues[id%int64(len(queues))] <- func() { job(c) }
	}
	for {
		select {
		case now := <-ticker.C:
			var due []models.Profile
			if repository.DB.Where("next <= ?", now).Find(&due).Error == nil {
				for _, p := range due {
					dispatch(p.ChatID, func(c *services.Chat) { c.Reminder(now) })
				}
			}
		case update, ok := <-updates:
			if !ok {
				return
			}
			m := update.Message
			if cb := update.CallbackQuery; cb != nil {
				m = cb.Message
				bot.Request(tg.NewCallback(cb.ID, ""))
			}
			if m == nil || m.Chat == nil || !m.Chat.IsPrivate() || m.Chat.ID <= 0 {
				continue
			}
			dispatch(m.Chat.ID, func(c *services.Chat) {
				if !c.Load() {
					return
				}
				if update.CallbackQuery != nil {
					Callbacks(c, update.CallbackQuery)
				} else if m.IsCommand() {
					Commands(c, m)
				} else {
					Messages(c, m)
				}
			})
		}
	}
}
