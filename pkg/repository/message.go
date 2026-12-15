package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"repeater/cmd/models"
)

func Owner(id int64) string { return fmt.Sprintf("tg:%d", id) }

func Languages(id int64) ([]string, error) {
	var langs []string
	err := DB.Model(&models.Languages{}).Where("username = ?", Owner(id)).Distinct("lang").Pluck("lang", &langs).Error
	return langs, err
}

func ensureLanguage(tx *gorm.DB, id int64, lang string) error {
	l := models.Languages{Username: Owner(id), Lang: lang}
	return tx.Where(&l).FirstOrCreate(&l).Error
}

func SelectLanguage(p *models.Profile, lang string, add bool) error {
	err := DB.Transaction(func(tx *gorm.DB) error {
		if add {
			if err := ensureLanguage(tx, p.ChatID, lang); err != nil {
				return err
			}
		}
		return tx.Model(p).Update("lang", lang).Error
	})
	return err
}

func AddWords(p models.Profile, words []models.Message) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		if len(words) == 0 {
			return errors.New("empty word list")
		}
		if p.Lang == "" {
			if err := tx.Model(&p).Update("lang", words[0].Lang).Error; err != nil {
				return err
			}
		}
		seen := map[string]bool{}
		for _, w := range words {
			if w.Lang == "" {
				return errors.New("missing dictionary")
			}
			if !seen[w.Lang] {
				if err := ensureLanguage(tx, p.ChatID, w.Lang); err != nil {
					return err
				}
				seen[w.Lang] = true
			}
			m := models.Message{Username: Owner(p.ChatID), Lang: w.Lang, Word: w.Word, Translate: w.Translate}
			if err := tx.Where(&m).FirstOrCreate(&m).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func Words(p models.Profile) *gorm.DB {
	return DB.Model(&models.Message{}).Where("username = ? AND lang = ?", Owner(p.ChatID), p.Lang)
}

func DeleteWord(p models.Profile, word string) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("username = ? AND lang = ? AND word = ?", Owner(p.ChatID), p.Lang, word).Delete(&models.Message{}).Error; err != nil {
			return err
		}
		return tx.Where("chat_id = ? AND lang = ?", p.ChatID, p.Lang).Delete(&models.Lesson{}).Error
	})
}
