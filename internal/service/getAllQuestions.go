package service

import (
	"hero_quiz/internal/entities"
	"hero_quiz/internal/storage"
)

func GetAllQuestions() ([]entities.Question, error) {
	return storage.GetAllQuestions()
}