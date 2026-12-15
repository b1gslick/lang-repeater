package services

import (
	"strings"
	"testing"
	"time"

	"repeater/cmd/models"
)

func TestSchedule(t *testing.T) {
	now := time.Date(2026, 1, 1, 22, 30, 0, 0, time.UTC)
	p := models.Profile{}
	for _, bad := range []string{"", "0", "169", "-2", "25:00", "10:00 +15", "12:00 foo", "3 junk"} {
		if schedule(bad, now, &p) {
			t.Errorf("accepted %q", bad)
		}
	}
	if !schedule("02:00 +3", now, &p) || !p.Next.Equal(now.Add(30*time.Minute)) || p.Hours != 24 {
		t.Fatal(p)
	}
	if !schedule("01:30", now, &p) || !p.Next.Equal(now.Add(24*time.Hour)) {
		t.Fatal(p)
	}
	if !schedule("4", now, &p) || !p.Next.Equal(now.Add(4*time.Hour)) || p.Hours != 4 {
		t.Fatal(p)
	}
	if !schedule("off", now, &p) || p.Next != nil {
		t.Fatal(p)
	}
}

func TestDailyCards(t *testing.T) {
	words := []models.Message{{Word: "one", Translate: "один"}, {Word: "two"}, {Word: "three"}, {Word: "four"}}
	if len(rotate(words[:1], 1)) != 1 || rotate(words, 1)[0].Word != "four" {
		t.Fatal("rotation")
	}
	l := models.Lesson{Cards: rotate(words, 0)}
	front, _ := card(l, 0, false)
	back, _ := card(l, 0, true)
	if len(l.Cards) != 3 || strings.Contains(front, "один") || !strings.Contains(back, "один") {
		t.Fatal(front, back)
	}
}
