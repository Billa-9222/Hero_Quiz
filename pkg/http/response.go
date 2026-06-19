package http

import (
	"encoding/json"
	"fmt"
	responses "hero_quiz/pkg/errors"
	"net/http"
)

type Response struct {
	Message string      `json:"message"`
	Payload interface{} `json:"payload"`
}

func (r *Response) Converter(rw http.ResponseWriter){
	statusCode := responses.StatusCode[r.Message]
	if statusCode == 0 {
		fmt.Println("This mf")
		statusCode = 500
		r.Message = responses.ErrInternalServer.Error()
	}

	resp, err := json.Marshal(r)
	if err != nil {
		fmt.Println("This second mf")
		r.Message = responses.ErrInternalServer.Error()
		statusCode = 500
		resp, _ = json.Marshal(r)
	}
	rw.WriteHeader(statusCode)
	rw.Write(resp)
}