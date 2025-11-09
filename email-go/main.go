package main

import (
	"log"
	"os"

	"github.com/nats-io/stan.go"
)

var natsConn stan.Conn

func main() {
	log.Println("Starting Email Service...")

	var err error
	natsConn, err = stan.Connect(
		os.Getenv("NATS_CLUSTER_ID"),
		os.Getenv("NATS_CLIENT_ID"),
		stan.NatsURL(os.Getenv("NATS_URL")),
	)
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer natsConn.Close()

	log.Println("Email service connected to NATS")
	log.Println("Listening for email events...")

	// Keep service running
	select {}
}
