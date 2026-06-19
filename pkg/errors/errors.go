package errors

import "errors"

var (
	ErrInternalServer = errors.New("Internal Server Error!")
	Success = errors.New("Successful!")
	NotFound = errors.New("Data not found")
	ErrBadRequest = errors.New("Incorrect request")
)

var StatusCode map[string]int = map[string]int{
	ErrInternalServer.Error(): 500,
	Success.Error(): 200,
	NotFound.Error(): 404,
	ErrBadRequest.Error(): 400,
}