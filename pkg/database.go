package pkg

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

const dbFile = "scheduler.db"

var db *sql.DB

// getDBPath возвращает путь к файлу БД.
func getDBPath() string {
	// Если указан TODO_DBFILE, используем его как путь к БД
	dbPath := os.Getenv("TODO_DBFILE")
	if dbPath == "" {
		dbPath = dbFile
	}
	return dbPath
}

// InitDB создает файл БД, таблицу и индекс при первом запуске.
func InitDB() (*sql.DB, error) {
	dbPath := getDBPath()

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	createTable := `
CREATE TABLE IF NOT EXISTS scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(255) NOT NULL DEFAULT "",
	comment TEXT NOT NULL DEFAULT "",
	repeat VARCHAR(128) NOT NULL DEFAULT ""
);`

	if _, err = conn.Exec(createTable); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("failed to create scheduler table: %w", err)
	}

	// Индекс ускоряет выборку задач по дате
	createIndex := `CREATE INDEX IF NOT EXISTS scheduler_date_idx ON scheduler(date);`
	if _, err = conn.Exec(createIndex); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("failed to create date index: %w", err)
	}

	db = conn
	return db, nil
}
