package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func ConnectDB() *sql.DB {
	connStr := "host=localhost port=5432 user=postgres password=postgres dbname=grpc_user_db sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("❌ Failed to connect DB: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("❌ DB not reachable: %v", err)
	}
	log.Println("✅ Connected to PostgreSQL")
	return db
}
