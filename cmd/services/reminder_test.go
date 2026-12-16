package services

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"repeater/cmd/models"
	"repeater/pkg/repository"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestTranslationQuestion(t *testing.T) {
	for input, want := range map[string]bool{
		"Как на греческом сказать привет?":    true,
		"как сказать «спасибо» по-гречески":   true,
		"Переведи «доброе утро» на испанский": true,
		"Как пройти на вокзал?":               false,
		"hello":                               false,
		"привет":                              false,
	} {
		if translationQuestion.MatchString(input) != want {
			t.Error(input)
		}
	}
}

// Uses a private schema in a rolled-back transaction. No real Telegram or Qwen calls.
func TestStoredReminder(t *testing.T) {
	dsn := os.Getenv("REPEATER_TEST_DSN")
	if dsn == "" {
		t.Skip("set REPEATER_TEST_DSN to run PostgreSQL integration test")
	}
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	defer tx.Rollback()
	if err := tx.Exec("CREATE SCHEMA repeater_test").Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("SET LOCAL search_path TO repeater_test").Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.AutoMigrate(&models.Profile{}, &models.Lesson{}, &models.Message{}, &models.Languages{}); err != nil {
		t.Fatal(err)
	}
	old := repository.DB
	defer func() { repository.DB = old }()
	repository.DB = tx

	var sends atomic.Int32
	var lastEdit atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "sendMessage") {
			sends.Add(1)
		}
		if strings.HasSuffix(r.URL.Path, "editMessageText") {
			lastEdit.Store(r.FormValue("text"))
		}
		fmt.Fprint(w, `{"ok":true,"result":{"id":1,"message_id":1}}`)
	}))
	defer srv.Close()
	bot, err := tg.NewBotAPIWithClient("test", srv.URL+"/bot%s/%s", http.DefaultClient)
	if err != nil {
		t.Fatal(err)
	}
	c := Chat{Bot: bot, ID: 77}
	if !c.Load() || repository.SelectLanguage(&c.Profile, "English", false) != nil {
		t.Fatal("profile")
	}
	c.PreviewID = 1
	c.Dictionaries = []string{"English", "Deutsch"}
	c.Pending = []models.Message{{Lang: "English", Word: "apple", Translate: "яблоко"}, {Word: "Apfel", Translate: "яблоко"}}
	c.Confirm(1, "yes")
	var count int64
	if tx.Model(&models.Message{}).Count(&count).Error != nil || count != 0 {
		t.Fatal("ambiguous batch saved")
	}
	c.Pending[1].Lang = "Deutsch"
	c.Confirm(1, "yes")
	c.Review(1, "0")
	if text := lastEdit.Load().(string); !strings.Contains(text, "apple") || strings.Contains(text, "яблоко") {
		t.Fatal(text)
	}
	c.Review(1, "3")
	if text := lastEdit.Load().(string); !strings.Contains(text, "Apfel") || !strings.Contains(text, "яблоко") {
		t.Fatal(text)
	}
	for lang, word := range map[string]string{"English": "apple", "Deutsch": "Apfel"} {
		var got []models.Message
		if err := repository.Words(models.Profile{ChatID: 77, Lang: lang}).Find(&got).Error; err != nil || len(got) != 1 || got[0].Word != word {
			t.Fatalf("%s: %v %v", lang, got, err)
		}
	}
	if langs, err := repository.Languages(77); err != nil || len(langs) != 2 {
		t.Fatal("languages", langs, err)
	}
	if langs, err := repository.Languages(78); err != nil || len(langs) != 0 {
		t.Fatal("cross-user leak")
	}
	first := Chat{Bot: bot, ID: 78}
	greek := []models.Message{{Lang: "греческий", Word: "Γεια σου", Translate: "привет"}}
	if !first.Load() || !first.save(greek) || !first.Load() || first.Profile.Lang != "греческий" {
		t.Fatal("first translation did not select its language")
	}
	if !c.save(greek) || !c.save(greek) || !c.Load() || c.Profile.Lang != "English" {
		t.Fatal("translation changed active language")
	}
	if repository.Words(models.Profile{ChatID: 77, Lang: "греческий"}).Count(&count).Error != nil || count != 1 {
		t.Fatal("translation not stored exactly once")
	}
	c.Schedule("09:00 +5")
	c = Chat{Bot: bot, ID: 77}
	if !c.Load() || c.Profile.Next == nil || c.Profile.Offset != 5 {
		t.Fatal("schedule not restored")
	}
	due := *c.Profile.Next
	lesson := models.Lesson{ChatID: c.ID, Lang: "English", Day: c.today(), Cards: []models.Message{{Word: "one", Translate: "один"}}, Examples: "One apple."}
	if err := tx.Create(&lesson).Error; err != nil {
		t.Fatal(err)
	}
	before := sends.Load()
	c.Reminder(due)
	c.Reminder(due)
	if !c.Load() || !c.Profile.Next.Equal(due.Add(24*time.Hour)) || sends.Load() != before+1 {
		t.Fatal("expected one reminder and next day scheduled")
	}
	t.Setenv("QWEN_API_KEY", "")
	if c.Profile.CardCount != 3 {
		t.Fatal("expected 3 daily cards by default")
	}
	for _, arg := range []string{"0", "51", "x"} {
		c.OpenCards(arg)
	}
	if !c.Load() || c.Profile.CardCount != 3 {
		t.Fatal("invalid setting changed count")
	}
	c.OpenCards("10")
	if !c.Load() || c.Profile.CardCount != 10 || !first.Load() || first.Profile.CardCount != 3 {
		t.Fatal("setting not persisted per chat")
	}
	resized, err := c.lesson()
	if err != nil || len(resized.Cards) != 1 || resized.CardCount != 10 {
		t.Fatal("short dictionary", resized, err)
	}
	c.Schedule("off")
	if !c.Load() || c.Profile.Next != nil {
		t.Fatal("reminder still enabled")
	}
}
