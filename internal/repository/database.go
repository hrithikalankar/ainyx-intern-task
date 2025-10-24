package repository

import (
	"database/sql"
	"log"
	
	"project1/configs"
	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB(cfg *configs.Config) error {
	var err error
	DB, err = sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		log.Printf("❌ Failed to open database: %v", err)
		return err
	}

	// Test connection
	if err := DB.Ping(); err != nil {
		log.Printf("❌ Database ping failed: %v", err)
		return err
	}

	// Create users table if not exists - CHANGED dob DATE → dob TEXT
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		dob TEXT NOT NULL
	);
	`

	_, err = DB.Exec(createTableSQL)
	if err != nil {
		log.Printf("❌ Failed to create table: %v", err)
		return err
	}

	log.Println("✅ SQLite database connected successfully")
	return nil
}

func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}