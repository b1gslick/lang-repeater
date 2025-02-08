package repository

import (
	"errors"
	"repeater/cmd/models"
	"repeater/cmd/utils"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func AddWord(update tgbotapi.Update, lang string, user string) error {
	words := strings.Split(update.Message.Text, "=")
	if len(words) < 2 {
		return &utils.BotError{Err: errors.New("word is to short, need to use 'Word=Translate' pattern")}
	}
	message := models.Message{
		Username:  user,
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

func GetAllLangs(user string) []string {
	var all []string
	var lang []models.Languages
	result := DB.Where("username = ?", user).Find(&lang)
	if result.Error == nil {
		for _, res := range lang {
			all = append(all, res.Lang)
		}
	}
	return all
}

func GetAllWordsByLang(lang string, user string) ([]models.Message, error) {
	var word []models.Message
	if result := DB.Where("username = ?", user).Where("lang = ?", lang).Find(&word); result.Error != nil {
		return word, result.Error
	}
	return word, nil
}

func AddLanguages(lang string, user string) error {
	l := models.Languages{
		Username:  user,
		CreatedAt: time.Now(),
		Lang:      lang,
	}
	if result := DB.Create(&l); result.Error != nil {
		return result.Error
	}
	return nil
}

func DeleteWord(word string, username string) error {
	if result := DB.Where("username = ?", username).Where("word = ?", word).Delete(&models.Message{}); result.Error != nil {
		return result.Error
	}
	return nil
}
