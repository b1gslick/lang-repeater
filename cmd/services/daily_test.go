package services

import (
	"strings"
	"testing"
	"time"

	"repeater/cmd/models"

	"github.com/google/uuid"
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

func TestResizeDailyCards(t *testing.T) {
	words := make([]models.Message, 12)
	for i := range words {
		words[i].ID = uuid.New()
	}
	initial := rotate(words, 3, 3, nil)
	large := rotate(words, 3, 10, initial)
	if len(large) != 10 || large[0] != initial[0] || large[2] != initial[2] {
		t.Fatal("lost today's cards")
	}
	seen := map[uuid.UUID]bool{}
	for _, w := range large {
		if seen[w.ID] {
			t.Fatal("repeated word")
		}
		seen[w.ID] = true
	}
	if small := rotate(words, 3, 1, large); len(small) != 1 || small[0] != initial[0] {
		t.Fatal("shrink")
	}
	if n := len(rotate(words, 3, 50, large)); n != len(words) {
		t.Fatal(n)
	}
}

func TestDailyCards(t *testing.T) {
	words := []models.Message{{Word: "one", Translate: "один"}, {Word: "two"}, {Word: "three"}, {Word: "four"}}
	if len(rotate(words[:1], 1, 3, nil)) != 1 || rotate(words, 1, 3, nil)[0].Word != "four" {
		t.Fatal("rotation")
	}
	l := models.Lesson{Cards: rotate(words, 0, 3, nil)}
	front, _ := card(l, 0, false)
	back, _ := card(l, 0, true)
	if len(l.Cards) != 3 || strings.Contains(front, "один") || !strings.Contains(back, "один") {
		t.Fatal(front, back)
	}
}
