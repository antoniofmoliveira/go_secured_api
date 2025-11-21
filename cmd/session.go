package main

import (
	"errors"
	"net/http"
)

var ErrAuthError = errors.New("Unauthorized")

func Authorize(r *http.Request) error {
	username := r.FormValue("username")
	user, ok := users[username]
	if !ok {
		return ErrAuthError
	}
	sessionToken, err := r.Cookie("session_token")
	if err != nil || sessionToken.Value != user.SessionToken {
		return ErrAuthError
	}

	csfrToken := r.Header.Get("X-CSRF-Token")
	if csfrToken != user.CSRFToken || csfrToken == "" {
		return ErrAuthError
	}

	return nil
}
