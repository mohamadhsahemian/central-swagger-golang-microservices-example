package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"github.com/nats-io/stan.go"
	"golang.org/x/crypto/bcrypt"
)

var (
	db       *sql.DB
	natsConn stan.Conn
	jwtKey   string
)

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Avatar    string    `json:"avatar"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
	Version   int       `json:"version"`
}

type CurrentUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

func main() {
	log.Println("Starting Auth Service...")

	// Get JWT key from environment
	jwtKey = os.Getenv("JWT_KEY")
	if jwtKey == "" {
		log.Fatalf("JWT_KEY environment variable must be defined")
	}

	// Validate environment variables
	requiredEnvVars := []string{"MYSQL_ROOT_PASSWORD", "DB_HOST", "DB_PORT", "DB_NAME", "NATS_URL", "NATS_CLUSTER_ID", "NATS_CLIENT_ID"}
	for _, envVar := range requiredEnvVars {
		if os.Getenv(envVar) == "" {
			log.Fatalf("%s must be defined", envVar)
		}
	}

	// Connect to MySQL
	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "3306"
	}

	dsn := "root:" + os.Getenv("MYSQL_ROOT_PASSWORD") + "@tcp(" + os.Getenv("DB_HOST") + ":" + dbPort + ")/" + os.Getenv("DB_NAME") + "?parseTime=true"
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	defer db.Close()

	// Wait for MySQL to be ready
	for i := 0; i < 30; i++ {
		err = db.Ping()
		if err == nil {
			break
		}
		log.Printf("Waiting for MySQL... (%d/30)", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("MySQL not ready after 60 seconds: %v", err)
	}

	log.Println("Connected to MySQL")

	// Create users table
	createTable()

	// Connect to NATS
	natsConn, err = stan.Connect(
		os.Getenv("NATS_CLUSTER_ID"),
		os.Getenv("NATS_CLIENT_ID"),
		stan.NatsURL(os.Getenv("NATS_URL")),
	)
	if err != nil {
		log.Printf("Warning: Failed to connect to NATS: %v", err)
	} else {
		defer natsConn.Close()
		log.Println("Connected to NATS")
	}

	// Setup routes
	r := mux.NewRouter()
	r.Use(corsMiddleware)
	r.Use(currentUserMiddleware)

	r.HandleFunc("/api/auth/signup", signupHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/auth/signin", signinHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/auth/signout", signoutHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/auth/current-user", currentUserHandler).Methods("GET", "OPTIONS")
	r.HandleFunc("/api/auth/update-password", updatePasswordHandler).Methods("POST", "OPTIONS")

	log.Println("Auth service listening on port 3000")
	log.Fatal(http.ListenAndServe(":3000", r))
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id VARCHAR(36) PRIMARY KEY,
		email VARCHAR(255) UNIQUE NOT NULL,
		name VARCHAR(255) UNIQUE NOT NULL,
		avatar VARCHAR(512) NOT NULL DEFAULT '',
		password VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		version INT DEFAULT 0
	)`

	_, err := db.Exec(query)
	if err != nil {
		log.Fatalf("Failed to create users table: %v", err)
	}
	log.Println("Users table ready")
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
