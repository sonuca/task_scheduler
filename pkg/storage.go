package pkg

import (
	"database/sql"
	"errors"
	"strconv"
)

// ErrTaskNotFound помечает ситуацию, когда задача не найдена.
var ErrTaskNotFound = errors.New("задача не найдена")

func mustDB() (*sql.DB, error) {
	if db == nil {
		return nil, errors.New("database not initialized")
	}
	return db, nil
}

// insertTask создает задачу и возвращает ее id.
func insertTask(date, title, comment, repeat string) (int64, error) {
	conn, err := mustDB()
	if err != nil {
		return 0, err
	}

	res, err := conn.Exec(
		`INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`,
		date, title, comment, repeat,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

// getTasks возвращает список задач, отсортированный по дате.
func getTasks(limit int) ([]taskItem, error) {
	conn, err := mustDB()
	if err != nil {
		return nil, err
	}

	rows, err := conn.Query(
		`SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date, id LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskItem, 0)
	for rows.Next() {
		var (
			id      int64
			date    string
			title   string
			comment string
			repeat  string
		)
		if err := rows.Scan(&id, &date, &title, &comment, &repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, taskItem{
			ID:      strconv.FormatInt(id, 10),
			Date:    date,
			Title:   title,
			Comment: comment,
			Repeat:  repeat,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

// getTaskByID ищет задачу по идентификатору.
func getTaskByID(rawID string) (taskItem, error) {
	id, err := validateTaskID(rawID)
	if err != nil {
		return taskItem{}, err
	}

	conn, err := mustDB()
	if err != nil {
		return taskItem{}, err
	}

	var task taskItem
	err = conn.QueryRow(
		`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`, id,
	).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return taskItem{}, ErrTaskNotFound
		}
		return taskItem{}, err
	}
	return task, nil
}

// updateTask обновляет все поля задачи.
func updateTask(rawID, date, title, comment, repeat string) error {
	id, err := validateTaskID(rawID)
	if err != nil {
		return err
	}

	conn, err := mustDB()
	if err != nil {
		return err
	}

	res, err := conn.Exec(
		`UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`,
		date, title, comment, repeat, id,
	)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrTaskNotFound
	}
	return nil
}

// updateTaskDate обновляет только дату у задачи.
func updateTaskDate(rawID, nextDate string) error {
	id, err := validateTaskID(rawID)
	if err != nil {
		return err
	}

	conn, err := mustDB()
	if err != nil {
		return err
	}

	res, err := conn.Exec(`UPDATE scheduler SET date = ? WHERE id = ?`, nextDate, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrTaskNotFound
	}
	return nil
}

// deleteTask удаляет задачу по id.
func deleteTask(rawID string) error {
	id, err := validateTaskID(rawID)
	if err != nil {
		return err
	}

	conn, err := mustDB()
	if err != nil {
		return err
	}

	res, err := conn.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrTaskNotFound
	}
	return nil
}
