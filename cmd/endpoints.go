package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"
)
const INVALID_METHOD = "Invalid Method"
const INVALID_USERNAME_OR_PASSWORD = "Invalid username or password"

func register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		er := http.StatusMethodNotAllowed
		http.Error(w, INVALID_METHOD, er)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	if len(username) < 3 || len(password) < 3 {
		er := http.StatusNotAcceptable
		http.Error(w, INVALID_USERNAME_OR_PASSWORD, er)
		return
	}

	if _, ok := users[username]; ok {
		er := http.StatusConflict
		http.Error(w, "User already exists", er)
		return
	}

	hashedPassword, _ := hashPassword(password)
	users[username] = Login{
		HashedPassword: hashedPassword,
	}

	fmt.Fprintf(w, "User registered successfully")

}

func login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		er := http.StatusMethodNotAllowed
		http.Error(w, INVALID_METHOD, er)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	user, ok := users[username]
	if !ok || !checkPasswordHash(password, user.HashedPassword) {
		er := http.StatusUnauthorized
		http.Error(w, INVALID_USERNAME_OR_PASSWORD , er)
		slog.Info(fmt.Sprintf("User %s: %s", username, INVALID_USERNAME_OR_PASSWORD))
		return
	}

	sessionToken := generateSessionToken(32)
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
	})

	user.SessionToken = sessionToken

	csrfToken := generateSessionToken(32)
	http.SetCookie(w, &http.Cookie{
		Name:     "csrf_token",
		Value:    csrfToken,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: false,
	})

	user.CSRFToken = csrfToken

	users[username] = user

	fmt.Fprintf(w, "Login successful")

}

func logout(w http.ResponseWriter, r *http.Request) {
	// if err := Authorize(r); err != nil {
	// 	er := http.StatusUnauthorized
	// 	http.Error(w, "Unauthorized", er)
	// 	return
	// }

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HttpOnly: true,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "csrf_token",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HttpOnly: false,
	})

	username := r.FormValue("username")
	user := users[username]
	user.SessionToken = ""
	user.CSRFToken = ""
	users[username] = user

	fmt.Fprintf(w, "Logout successful")
}

func protected(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		er := http.StatusMethodNotAllowed
		http.Error(w, INVALID_METHOD, er)
		return
	}

	// if err := Authorize(r); err != nil {
	// 	er := http.StatusUnauthorized
	// 	http.Error(w, "Unauthorized", er)
	// 	return
	// }

	uername := r.FormValue("username")
	fmt.Fprintf(w, "CSRF validation successful! Welcome %s", uername)
}

func panic(w http.ResponseWriter, r *http.Request) {
	var tmp *int
	*tmp += 1
}
