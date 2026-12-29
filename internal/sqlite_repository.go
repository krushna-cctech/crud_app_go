package internal

import (
	"database/sql"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type SQLiteRepo struct {
	db *sql.DB
}

func NewSQLiteRepo(databasePath string) (*SQLiteRepo, error) {
	db, err := sql.Open("sqlite", databasePath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // why we added this line because sqlite does not support multiple concurrent writers, so we limit the number of open connections to 1.
	db.SetMaxIdleConns(1) // limit the number of idle connections to 1 as well, to avoid having multiple idle connections that could lead to "database is locked" errors.

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	const createTable = `
CREATE TABLE IF NOT EXISTS todos (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	description TEXT NOT NULL,
	status TEXT NOT NULL,
	created_at TEXT NOT NULL
)`
	if _, err := db.Exec(createTable); err != nil {
		db.Close()
		return nil, err
	}

	return &SQLiteRepo{db: db}, nil
}

func (r *SQLiteRepo) Close() error {
	return r.db.Close()
}

func (r *SQLiteRepo) CreateTodo(todo Todo) (Todo, error) {
	if todo.Title == "" {
		return Todo{}, ErrInvalidTodo
	}
	if todo.Status == "" {
		todo.Status = StatusTodo
	}
	todo.CreatedAt = time.Now().UTC()

	result, err := r.db.Exec(
		`INSERT INTO todos (title, description, status, created_at) VALUES (?, ?, ?, ?)`,
		todo.Title,
		todo.Description,
		todo.Status,
		todo.CreatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return Todo{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return Todo{}, err
	}
	todo.ID = int(id)
	return todo, nil
}

func (r *SQLiteRepo) ReadTodo(id int) (Todo, error) {
	row := r.db.QueryRow(
		`SELECT id, title, description, status, created_at FROM todos WHERE id = ?`,
		id,
	)
	return scanTodo(row)
}

func (r *SQLiteRepo) ReadAllTodo(filter TodoFilter) (TodoPage, error) {
	query := `SELECT id, title, description, status, created_at FROM todos WHERE 1 = 1`
	args := make([]any, 0)

	if filter.Status != "" {
		query += ` AND status = ?`
		args = append(args, filter.Status)
	}
	if filter.Title != "" {
		query += ` AND lower(title) LIKE ?`
		args = append(args, "%"+strings.ToLower(filter.Title)+"%")
	}
	if filter.Cursor > 0 {
		query += ` AND id > ?`
		args = append(args, filter.Cursor)
	}
	query += ` ORDER BY id`

	pageSize := filter.Limit
	if pageSize <= 0 {
		pageSize = 20
	}
	query += ` LIMIT ?`
	args = append(args, pageSize+1)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return TodoPage{}, err
	}
	defer rows.Close()

	todos := make([]Todo, 0)
	for rows.Next() {
		todo, err := scanTodoRows(rows)
		if err != nil {
			return TodoPage{}, err
		}
		todos = append(todos, todo)
	}
	if err := rows.Err(); err != nil {
		return TodoPage{}, err
	}

	var nextCursor *int
	if len(todos) > pageSize {
		todos = todos[:pageSize]
		cursor := todos[len(todos)-1].ID
		nextCursor = &cursor
	}
	return TodoPage{Data: todos, NextCursor: nextCursor}, nil
}

func (r *SQLiteRepo) UpdateTodo(id int, todo Todo) (Todo, error) {
	if todo.Title == "" {
		return Todo{}, ErrInvalidTodo
	}

	existing, err := r.ReadTodo(id)
	if err != nil {
		return Todo{}, err
	}
	if todo.Status == "" {
		todo.Status = StatusTodo
	}
	todo.ID = id
	todo.CreatedAt = existing.CreatedAt

	result, err := r.db.Exec(
		`UPDATE todos SET title = ?, description = ?, status = ?, created_at = ? WHERE id = ?`,
		todo.Title,
		todo.Description,
		todo.Status,
		todo.CreatedAt.Format(time.RFC3339Nano),
		id,
	)
	if err != nil {
		return Todo{}, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return Todo{}, err
	}
	if rowsAffected == 0 {
		return Todo{}, ErrTodoNotFound
	}
	return todo, nil
}

func (r *SQLiteRepo) DeleteTodo(id int) error {
	result, err := r.db.Exec(`DELETE FROM todos WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrTodoNotFound
	}
	return nil
}

type todoScanner interface {
	Scan(dest ...any) error
}

func scanTodo(row todoScanner) (Todo, error) {
	todo, err := scanTodoRows(row)
	if err == sql.ErrNoRows {
		return Todo{}, ErrTodoNotFound
	}
	return todo, err
}

func scanTodoRows(row todoScanner) (Todo, error) {
	var todo Todo
	var createdAt string
	if err := row.Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Status,
		&createdAt,
	); err != nil {
		return Todo{}, err
	}

	parsedCreatedAt, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return Todo{}, err
	}
	todo.CreatedAt = parsedCreatedAt
	return todo, nil
}
