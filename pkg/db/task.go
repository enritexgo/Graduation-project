package db

import (
	"database/sql"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// AddTask добавляет задачу в базу данных
func AddTask(task *Task) (int64, error) {
	var (
		res sql.Result
		id  int64
		err error
	)
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	if res, err = DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat); err != nil {
		return 0, fmt.Errorf("failed to add task: %w", err)
	}

	if id, err = res.LastInsertId(); err != nil {
		return 0, fmt.Errorf("failed to get last insert ID: %w", err)
	}

	return id, nil
}

// Tasks возвращает список задач
func Tasks(limit int, search string) ([]*Task, error) {

	var (
		query string
		err   error
		rows  *sql.Rows
	)

	if search == "" {
		query = `SELECT * FROM scheduler ORDER BY date  LIMIT ?`
		rows, err = DB.Query(query, limit)
	} else if len(search) == 10 && search[2] == '.' && search[5] == '.' {
		date := strings.Split(search, ".")
		query = `SELECT * FROM scheduler WHERE date LIKE ? ORDER BY date LIMIT ?`
		rows, err = DB.Query(query, date[2]+date[1]+date[0], limit)
	} else {
		query = `SELECT * FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date LIMIT ?`
		likeQuery := `%` + search + `%`
		rows, err = DB.Query(query, likeQuery, likeQuery, limit)
	}

	if err != nil {
		return nil, fmt.Errorf("invalid search tasks: %w", err)
	}

	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, fmt.Errorf("invalid scan tasks: %w", err)
		}
		tasks = append(tasks, &task)
	}

	return tasks, nil
}

// GetTask возвращает задачу по ID
func GetTask(id string) (*Task, error) {
	var (
		query string
		err   error
		task  Task
	)
	query = "SELECT * FROM scheduler WHERE id = ?"
	if err = DB.QueryRow(query, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err == sql.ErrNoRows {
		return nil, fmt.Errorf("invalid task id: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("invalid get task: %w", err)
	}
	return &task, nil
}

// UpdateTask обновляет задачу в базе данных
func UpdateTask(task *Task) error {
	var (
		query string
		err   error
		count int64
		res   sql.Result
	)
	query = "UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?"

	if res, err = DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID); err != nil {
		return fmt.Errorf("invalid db update: %w", err)
	}

	if count, err = res.RowsAffected(); err != nil {
		return fmt.Errorf("invalid update checking: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("invalid task id: %s", task.ID)
	}

	return nil
}

// DeleteTask удаляет задачу из базы данных
func DeleteTask(id string) error {
	var (
		query string
		err   error
		count int64
		res   sql.Result
	)
	query = "DELETE FROM scheduler WHERE id = ?"
	if res, err = DB.Exec(query, id); err != nil {
		return fmt.Errorf("invalid delete: %w", err)
	}

	if count, err = res.RowsAffected(); err != nil {
		return fmt.Errorf("invalid get count: %w", err)
	}

	if count == 0 {
		return fmt.Errorf("invalid task id: %s", id)
	}

	return nil
}

// UpdateDate обновляет дату задачи в базе данных
func UpdateDate(id string, date string) error {
	var (
		query string
		err   error
		count int64
		res   sql.Result
	)
	query = "UPDATE scheduler SET date = ? WHERE id = ?"
	if res, err = DB.Exec(query, date, id); err != nil {
		return fmt.Errorf("invalid date update: %w", err)
	}

	if count, err = res.RowsAffected(); err != nil {
		return fmt.Errorf("invalid updated date checking: %w", err)
	}

	if count == 0 {
		return fmt.Errorf("invalid task id: %s", id)
	}

	return nil
}
