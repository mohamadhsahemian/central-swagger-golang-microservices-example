package main

import (
	"context"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func currentUserMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil || cookie.Value == "" {
			next.ServeHTTP(w, r)
			return
		}

		// Parse JWT token
		token, err := jwt.ParseWithClaims(cookie.Value, &jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtKey), nil
		})

		if err != nil || !token.Valid {
			next.ServeHTTP(w, r)
			return
		}

		// Extract claims
		claims, ok := token.Claims.(*jwt.MapClaims)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}

		// Create CurrentUser from claims
		currentUser := &CurrentUser{
			ID:    (*claims)["id"].(string),
			Email: (*claims)["email"].(string),
		}

		ctx := context.WithValue(r.Context(), "currentUser", currentUser)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}
