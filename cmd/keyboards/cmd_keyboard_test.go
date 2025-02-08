package keyboards_test

import (
	"fmt"
	"repeater/cmd/keyboards"
	"repeater/cmd/utils"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestQuizKeyboard(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		qz   utils.QuizWord
		want tgbotapi.InlineKeyboardMarkup
	}{
		{
			// 	name: "test",
			// 	qz:   []utils.QuizWord{},
			// 	want: {},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := keyboards.QuizKeyboard(tt.qz)
			fmt.Printf("%v", got)
			// TODO: update the condition below to compare got with tt.want.
			if 1 < 0 {
				t.Errorf("QuizKeyboard() = %v, want %v", got, tt.want)
			}
		})
	}
}
