package utils

import "repeater/cmd/models"

type State struct {
	Profile      models.Profile
	Phase        string
	Pending      []models.Message
	Dictionaries []string
	Existing     int
	PreviewID    int
	Quiz         []QuizWord
	QuestionID   int
	Correct      int
	Wrong        []string
}
type QuizWord struct {
	Word, Answer string
	Variants     []string
}
