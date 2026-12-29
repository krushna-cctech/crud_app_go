package internal

import (
	"errors"
	"time"
)

type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

var (
	ErrInvalidTodo  = errors.New("Invalid Todo")
	ErrTodoNotFound = errors.New("Todo not found")
)

type Todo struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type TodoFilter struct {
	Status Status
	Title  string
	Cursor int
	Limit  int
}

type TodoPage struct {
	Data       []Todo `json:"data"`
	NextCursor *int   `json:"next_cursor"`
}
