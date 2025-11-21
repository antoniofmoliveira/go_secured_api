package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
)

var middleWare = []func(http.HandlerFunc) http.HandlerFunc{recoverMiddleware, authMiddleware, logginMiddleware}

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		if err := Authorize(r); err != nil {
			er := http.StatusUnauthorized
			http.Error(w, "Unauthorized", er)
			return
		}
		next(w, r)
	}
}

func logginMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info(fmt.Sprintf("User %s Hit Endpoint", r.FormValue("username")))
		next(w, r)
	}
}

func recoverMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				slog.Error(fmt.Sprintf("Recovered from panic: %v", err))
				slog.Error(string(debug.Stack()))
				er := http.StatusInternalServerError
				http.Error(w, "Internal Server Error", er)
			}
		}()
		next(w, r)
	}
}

func apllyMiddleWare(next http.HandlerFunc) http.HandlerFunc {
	for _, m := range middleWare {
		next = m(next)
	}
	return next
}
