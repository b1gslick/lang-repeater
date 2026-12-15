package keyboards_test

import (
	"strings"
	"testing"

	"repeater/cmd/keyboards"
	"repeater/cmd/utils"
)

func TestQuizKeyboard(t *testing.T) {
	q := utils.QuizWord{Answer: strings.Repeat("слово", 15), Variants: []string{"другое", "ещё"}}
	seen := map[string]bool{}
	for _, row := range keyboards.QuizKeyboard(q).InlineKeyboard {
		for _, btn := range row {
			if btn.CallbackData == nil || len(*btn.CallbackData) > 64 || seen[*btn.CallbackData] {
				t.Fatal(btn)
			}
			seen[*btn.CallbackData] = true
		}
	}
	if len(seen) != 3 {
		t.Fatal(seen)
	}
}
