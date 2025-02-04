package utils

import (
	"fmt"
	"repeater/cmd/models"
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
	Langs      []string
	Current    string
	Phase      phase
	TrainWords []models.Message
}

type QuizWord struct {
	Word     string
	Answer   string
	Variants []string
}

type QuizSet struct {
	words []QuizWord
}

type BotError struct {
	Err error
}

func (m *BotError) Error() string {
	return fmt.Sprintf("err %v", m.Err)
}
