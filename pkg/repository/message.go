package repository

import (
	"errors"
	"repeater/cmd/models"
	"repeater/cmd/utils"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func AddWord(update tgbotapi.Update, lang string) error {
	words := strings.Split(update.Message.Text, "=")
	if len(words) < 2 {
		return &utils.BotError{Err: errors.New("word is to short, need to use 'Word=Translate' pattern")}
	}
	message := models.Message{
		CreatedAt: time.Now(),
		Lang:      lang,
		Word:      words[0],
		Translate: words[1],
	}

	if result := DB.Create(&message); result.Error != nil {
		return result.Error
	}
	return nil
}

func GetAllLangs() []string {
	var all []string
	var lang []models.Languages
	result := DB.Find(&lang)
	if result.Error == nil {
		for _, res := range lang {
			all = append(all, res.Lang)
		}
	}
	return all
}

func GetAllWordsByLang(lang string) ([]models.Message, error) {
	var word []models.Message
	if result := DB.Where("Lang = ?", lang).Find(&word); result.Error != nil {
		return word, result.Error
	}
	return word, nil
}

func AddLanguages(lang string) error {
	l := models.Languages{
		CreatedAt: time.Now(),
		Lang:      lang,
	}
	if result := DB.Create(&l); result.Error != nil {
		return result.Error
	}
	return nil
}
