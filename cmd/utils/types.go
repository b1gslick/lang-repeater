package utils

import (
	"fmt"
)

type phase string

const (
	START     phase = "start"
	LANG      phase = "lang"
	SET       phase = "set"
	MESSAGE   phase = "message"
	TRAIN     phase = "train"
	CHALLENGE phase = "challenge"
	QUIZ      phase = "quiz"
)

type State struct {
	Langs   []string
	Current string
	Phase   phase
	Quizs   []QuizWord
	Result  Result
}

type Result struct {
	CurrentIndex  int
	CurrWord      QuizWord
	WrongWords    []QuizWord
	CorrectAnswer int
}

type QuizWord struct {
	Word     string
	Answer   string
	Variants []string
}

type BotError struct {
	Err error
}

func (m *BotError) Error() string {
	return fmt.Sprintf("err %v", m.Err)
}
