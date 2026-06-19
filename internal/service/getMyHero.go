package service

import (
	"hero_quiz/internal/entities"
	"hero_quiz/internal/storage"
	responses "hero_quiz/pkg/errors"
)

func GetMyHero(user entities.User) (result entities.Result, err error){
	if user.Nickname == "" || user.Answers == nil{
		err = responses.ErrBadRequest
		return 
	}

	result, err = storage.GetMyHero(user)
	if err != nil {
		return result, err 
	}

	return result, nil
}