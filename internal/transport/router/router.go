package router

import (
	"hero_quiz/internal/transport/handler"
	"hero_quiz/internal/transport/mw"
	"net/http"

	"github.com/gorilla/mux"
)

func AllRoutes() *mux.Router {
	router := mux.NewRouter()
	router.Use(mw.CORS)

	router.HandleFunc("/results", handler.GetMyHero).Methods("POST")
	router.HandleFunc("/results", handler.GetAllResults).Methods("GET")
	router.HandleFunc("/results/{id}", handler.RetakeQuiz).Methods("PUT")
	router.HandleFunc("/results/{id}", handler.DeleteResult).Methods("DELETE")
	router.HandleFunc("/questions", handler.GetAllQuestions).Methods("GET")
	router.PathPrefix("/images/").Handler(http.StripPrefix("/images/", http.FileServer(http.Dir("C:/Users/PC/Desktop/superheroes/"))))
	return router
}
