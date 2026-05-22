package config

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() *sql.DB {
	db, err := sql.Open("mysql", "root:@tcp(localhost:3306)/db_products?parseTime=true")
	if err != nil {
		log.Fatal("Error opening database:", err)
	}

	// Test connection
	err = db.Ping()
	if err != nil {
		log.Fatal("Error connecting to database:", err)
	}

	log.Println("✓ Connected to database successfully")
	DB = db
	return db
}
