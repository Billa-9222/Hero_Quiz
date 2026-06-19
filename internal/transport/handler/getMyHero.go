package handler

import (
	"encoding/json"
	"fmt"
	"hero_quiz/internal/entities"
	"hero_quiz/internal/service"
	responses "hero_quiz/pkg/errors"
	httpResponser "hero_quiz/pkg/http"
	"net/http"
)

func GetMyHero(w http.ResponseWriter, r *http.Request) {
	var resp httpResponser.Response
	defer resp.Converter(w)

	var user entities.User

	jsonBody := json.NewDecoder(r.Body)
	err := jsonBody.Decode(&user)
	if err != nil {
		resp.Message = responses.ErrBadRequest.Error()
		return 
	}

	result, err := service.GetMyHero(user)
	if err != nil{
		resp.Message = err.Error()
		return 
	}

	if r.Header.Get("Accept") == "text/html" {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `
			<h1>You are %s </h1>
			<img src="%s" width="300"/>
			<p>%s</p>
			<p>Your ID: %s</p>
		`, result.HeroName, result.Image, result.Description, result.ID)
		resp.Message = responses.Success.Error()
		return 
	}

	resp.Message = responses.Success.Error()
	resp.Payload = result
}
