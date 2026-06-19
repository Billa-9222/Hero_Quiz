package main

import (
	"fmt"
	"hero_quiz/internal/transport/router"
	"hero_quiz/pkg/database"
	"net/http"

	_ "github.com/lib/pq"
)

func main() {
	db := database.DB()
	defer db.Close()

	fmt.Println("listening localhost:8888")
	http.ListenAndServe("localhost:8888", router.AllRoutes())
}

// use logs as well
// DEBUT
// Error
// FATAL
// WARNING
// INFO

//token 
//chan & goroutines - do i need these 

//JWT, jwt.MapClaim, jwt.SigningMethodHS256, 
//exp

//Context() || r.Context()

