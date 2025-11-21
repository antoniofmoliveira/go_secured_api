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
	http.HandleFunc("/register", recoverMiddleware(register))
	http.HandleFunc("/login", recoverMiddleware(login))
	http.HandleFunc("/logout", apllyMiddleWare(logout))
	http.HandleFunc("/protected", apllyMiddleWare(protected))
	http.HandleFunc("/panic", recoverMiddleware(panic))

	http.ListenAndServe(":8080", nil)
}
