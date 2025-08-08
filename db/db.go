package db

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sql.DB

func Connect() {
	var err error
	dsn := os.Getenv("DATABASE_URL")
	DB, err = sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Database connection error:", err)
	}
	if err = DB.Ping(); err != nil {
		log.Fatal("Database ping error:", err)
	}
	log.Println("✅ Connected to PostgreSQL")
}
