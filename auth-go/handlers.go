package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type SignupRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type SigninRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UpdatePasswordRequest struct {
	Password string `json:"password"`
}

type ErrorResponse struct {
	Errors []map[string]string `json:"errors"`
}

func sendError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{
		Errors: []map[string]string{
			{"message": message},
		},
	})
}

func signupHandler(w http.ResponseWriter, r *http.Request) {
	var req SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		sendError(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	// Check if user already exists
	var existingID string
	err := db.QueryRow("SELECT id FROM users WHERE email = ?", req.Email).Scan(&existingID)
	if err == nil {
		sendError(w, "Email already in use", http.StatusBadRequest)
		return
	}

	// Hash password
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		sendError(w, "Failed to process password", http.StatusInternalServerError)
		return
	}

	// Create user
	user := User{
		ID:        uuid.New().String(),
		Email:     req.Email,
		Name:      req.Name,
		Avatar:    "",
		Password:  hashedPassword,
		CreatedAt: time.Now(),
		Version:   0,
	}

	if user.Name == "" {
		user.Name = user.Email
	}

	_, err = db.Exec(
		"INSERT INTO users (id, email, name, avatar, password, created_at, version) VALUES (?, ?, ?, ?, ?, ?, ?)",
		user.ID, user.Email, user.Name, user.Avatar, user.Password, user.CreatedAt, user.Version,
	)
	if err != nil {
		sendError(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	// Generate JWT
	jwt, _ := generateJWT(user.ID, user.Email)

	// Set cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    jwt,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,         // Set to true in production with HTTPS
		MaxAge:   3600 * 24 * 7, // 7 days
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	var req SigninRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		sendError(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	// Find user
	var user User
	err := db.QueryRow(
		"SELECT id, email, name, avatar, password, created_at, version FROM users WHERE email = ?",
		req.Email,
	).Scan(&user.ID, &user.Email, &user.Name, &user.Avatar, &user.Password, &user.CreatedAt, &user.Version)

	if err == sql.ErrNoRows {
		sendError(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}
	if err != nil {
		sendError(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Check password
	if !checkPasswordHash(req.Password, user.Password) {
		sendError(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Generate JWT
	jwt, _ := generateJWT(user.ID, user.Email)

	// Set cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    jwt,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		MaxAge:   3600 * 24 * 7,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func signoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   "session",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{})
}

func currentUserHandler(w http.ResponseWriter, r *http.Request) {
	currentUser := r.Context().Value("currentUser")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"currentUser": currentUser,
	})
}

func updatePasswordHandler(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := r.Context().Value("currentUser").(*CurrentUser)
	if !ok || currentUser == nil {
		sendError(w, "Not authenticated", http.StatusUnauthorized)
		return
	}

	var req UpdatePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Password == "" {
		sendError(w, "Password is required", http.StatusBadRequest)
		return
	}

	// Hash new password
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		sendError(w, "Failed to process password", http.StatusInternalServerError)
		return
	}

	// Update password
	_, err = db.Exec("UPDATE users SET password = ? WHERE id = ?", hashedPassword, currentUser.ID)
	if err != nil {
		sendError(w, "Failed to update password", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func generateJWT(id, email string) (string, error) {
	// Create JWT token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    id,
		"email": email,
		"exp":   time.Now().Add(time.Hour * 24 * 7).Unix(), // 7 days expiration
		"iat":   time.Now().Unix(),
	})

	// Sign the token with the secret key
	tokenString, err := token.SignedString([]byte(jwtKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
