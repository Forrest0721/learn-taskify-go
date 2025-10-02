package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// Init PostgreSQL
func PostgreSQLInit(dbUrl string) {
	var err error
	DB, err = sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	log.Println("Successfully connected to PostgreSQL database")

	// Create tasks table if not exists
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS tasks (
		id SERIAL PRIMARY KEY,
		task_id VARCHAR(255) UNIQUE NOT NULL,
		title VARCHAR(255) NOT NULL,
		description TEXT,
		is_done BOOLEAN DEFAULT false,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = DB.Exec(createTableQuery)
	if err != nil {
		log.Fatal("Failed to create tasks table:", err)
	}

	log.Println("Tasks table ready")
}

// Close database connection
func Close() {
	if DB != nil {
		DB.Close()
	}
}
