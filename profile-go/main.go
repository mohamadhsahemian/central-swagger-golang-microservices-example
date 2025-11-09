package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/nats-io/stan.go"
)

var db *sql.DB
var natsConn stan.Conn

type Profile struct {
	ID          string    `json:"id"`
	UserID      string    `json:"userId"`
	DisplayName string    `json:"displayName"`
	Bio         string    `json:"bio"`
	CreatedAt   time.Time `json:"createdAt"`
}

func main() {
	log.Println("Starting Profile Service...")

	dsn := "root:" + os.Getenv("MYSQL_ROOT_PASSWORD") + "@tcp(" + os.Getenv("DB_HOST") + ":3306)/" + os.Getenv("DB_NAME") + "?parseTime=true"
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	defer db.Close()

	for i := 0; i < 30; i++ {
		if err = db.Ping(); err == nil {
			break
		}
		log.Printf("Waiting for MySQL... (%d/30)", i+1)
		time.Sleep(2 * time.Second)
	}

	createProfilesTable()

	natsConn, err = stan.Connect(
		os.Getenv("NATS_CLUSTER_ID"),
		os.Getenv("NATS_CLIENT_ID"),
		stan.NatsURL(os.Getenv("NATS_URL")),
	)
	if err != nil {
		log.Printf("Warning: NATS connection failed: %v", err)
	} else {
		defer natsConn.Close()
	}

	r := mux.NewRouter()
	r.Use(corsMiddleware)

	r.HandleFunc("/api/profiles/{userId}", getProfileHandler).Methods("GET", "OPTIONS")
	r.HandleFunc("/api/profiles/{userId}", updateProfileHandler).Methods("PUT", "OPTIONS")

	log.Println("Profile service listening on port 3000")
	log.Fatal(http.ListenAndServe(":3000", r))
}

func createProfilesTable() {
	query := `CREATE TABLE IF NOT EXISTS profiles (
		id VARCHAR(36) PRIMARY KEY,
		user_id VARCHAR(36) UNIQUE NOT NULL,
		display_name VARCHAR(255),
		bio TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`
	if _, err := db.Exec(query); err != nil {
		log.Fatalf("Failed to create profiles table: %v", err)
	}
	log.Println("Profiles table ready")
}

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

func getProfileHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["userId"]

	var profile Profile
	err := db.QueryRow("SELECT id, user_id, display_name, bio, created_at FROM profiles WHERE user_id = ?", userID).
		Scan(&profile.ID, &profile.UserID, &profile.DisplayName, &profile.Bio, &profile.CreatedAt)

	if err == sql.ErrNoRows {
		// Create default profile
		profile = Profile{
			ID:          uuid.New().String(),
			UserID:      userID,
			DisplayName: "User " + userID[:8],
			CreatedAt:   time.Now(),
		}
		db.Exec("INSERT INTO profiles (id, user_id, display_name, created_at) VALUES (?, ?, ?, ?)",
			profile.ID, profile.UserID, profile.DisplayName, profile.CreatedAt)
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}

func updateProfileHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["userId"]

	var req struct {
		DisplayName string `json:"displayName"`
		Bio         string `json:"bio"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	_, err := db.Exec("UPDATE profiles SET display_name = ?, bio = ? WHERE user_id = ?",
		req.DisplayName, req.Bio, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Profile updated"})
}
