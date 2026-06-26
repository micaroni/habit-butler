package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	database "github.com/micaroni/habit-butler/db"
)

// start db
// start server
// listen on a port
func init() {
	godotenv.Load()
}

func main() {
	gooseDB := os.Getenv("GOOSE_DBSTRING")
	if gooseDB == "" {
		fmt.Println("Error: GOOSE_DBSTRING failed to load")
	}
	dbURL := os.Getenv("DATBASE_URL")
	if dbURL == "" {
		fmt.Println("Error: DATABASE_URL failed to load")
	}

	conn, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		fmt.Println("Unable to conect to database:", err)
		os.Exit(1)
	}
	defer conn.Close()

	ctx := context.Background()

	// Test the connection
	if err := conn.Ping(context.Background()); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	if err := database.RunMigrations(ctx, dbURL); err != nil {
		log.Println("failed to run migrations")
	}

	fmt.Println("Server listening on :5678")
	if err = http.ListenAndServe(":5678", nil); err != nil {
		log.Fatal(err)
	}
}
