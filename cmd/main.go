package main

import (
	"net/http"
)

type Login struct {
	HashedPassword string
	SessionToken   string
	CSRFToken      string
}

// key is the username
var users = map[string]Login{}

func main() {
	http.HandleFunc("/register", recoverMiddleware(loggingMiddleware(register)))
	http.HandleFunc("/login", recoverMiddleware(loggingMiddleware(login)))
	http.HandleFunc("/logout", apllyMiddleWares(logout))
	http.HandleFunc("/protected", apllyMiddleWares(protected))
	http.HandleFunc("/panic", recoverMiddleware(loggingMiddleware(panic)))

	http.ListenAndServe(":8080", nil)
}
