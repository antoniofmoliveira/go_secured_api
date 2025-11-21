package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
)

var middleWares = []func(http.HandlerFunc) http.HandlerFunc{recoverMiddleware, authMiddleware, loggingMiddleware}

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		if err := Authorize(r); err != nil {
			er := http.StatusUnauthorized
			http.Error(w, "Unauthorized", er)
			slog.Info(fmt.Sprintf("User %s unauthorized", r.FormValue("username")))
			return
		}
		next(w, r)
	}
}

func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info(fmt.Sprintf("User %s Hit Endpoint %s", r.FormValue("username"), r.URL.Path, ))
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

func apllyMiddleWares(next http.HandlerFunc) http.HandlerFunc {
	for _, m := range middleWares {
		next = m(next)
	}
	return next
}
