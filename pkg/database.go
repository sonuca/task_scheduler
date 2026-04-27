package pkg

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

const dbFile = "scheduler.db"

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
func InitDB() error {
	dbPath := getDBPath()

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	createTable := `
CREATE TABLE IF NOT EXISTS scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(255) NOT NULL DEFAULT "",
	comment TEXT NOT NULL DEFAULT "",
	repeat VARCHAR(128) NOT NULL DEFAULT ""
);`

	if _, err = db.Exec(createTable); err != nil {
		return fmt.Errorf("failed to create scheduler table: %w", err)
	}

	// Индекс ускоряет выборку задач по дате
	createIndex := `CREATE INDEX IF NOT EXISTS scheduler_date_idx ON scheduler(date);`
	if _, err = db.Exec(createIndex); err != nil {
		return fmt.Errorf("failed to create date index: %w", err)
	}

	return nil
}
