package handler

import (
	"hero_quiz/internal/service"
	responses "hero_quiz/pkg/errors"
	httpResponser "hero_quiz/pkg/http"
	"net/http"
)

func GetAllQuestions(w http.ResponseWriter, r *http.Request) {
	var resp httpResponser.Response
	defer resp.Converter(w)

	questions, err := service.GetAllQuestions()
	if err != nil {
		resp.Message = responses.ErrBadRequest.Error()
		return 
	}

	resp.Message = responses.Success.Error()
	resp.Payload = questions

}
