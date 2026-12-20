package internal

import (
	"sort"
	"strings"
	"sync"
	"time"
)

type InMemoryRepo struct {
	mtx    sync.Mutex
	todos  map[int]Todo
	nextId int
}

func NewMemoryRepo() *InMemoryRepo {
	return &InMemoryRepo{
		todos:  make(map[int]Todo),
		nextId: 1,
	}
}

func (r *InMemoryRepo) CreateTodo(todo Todo) (Todo, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	if todo.Title == "" {
		return Todo{}, ErrInvalidTodo
	}
	todo.ID = r.nextId
	r.nextId++
	if todo.Status == "" {
		todo.Status = StatusTodo
	}
	todo.CreatedAt = time.Now()
	r.todos[todo.ID] = todo
	return todo, nil
}

func (r *InMemoryRepo) ReadTodo(id int) (Todo, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	if todo, exists := r.todos[id]; exists {
		return todo, nil
	}
	return Todo{}, ErrTodoNotFound
}

func (r *InMemoryRepo) ReadAllTodo(filter TodoFilter) ([]Todo, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	todos := make([]Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		if filter.Status != "" && todo.Status != filter.Status {
			continue
		}
		if filter.Title != "" && !strings.Contains(strings.ToLower(todo.Title), strings.ToLower(filter.Title)) {
			continue
		}
		todos = append(todos, todo)
	}
	sort.Slice(todos, func(i, j int) bool {
		return todos[i].ID < todos[j].ID
	})
	if filter.Offset > 0 && filter.Offset < len(todos) {
		todos = todos[filter.Offset:]
	} else if filter.Offset >= len(todos) {
		todos = []Todo{}
	}
	if filter.Limit > 0 && filter.Limit < len(todos) {
		todos = todos[:filter.Limit]
	}
	return todos, nil
}

func (r *InMemoryRepo) UpdateTodo(id int, todo Todo) (Todo, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	existing, exists := r.todos[id]
	if !exists {
		return Todo{}, ErrTodoNotFound
	}
	if todo.Title == "" {
		return Todo{}, ErrInvalidTodo
	}
	if todo.Status == "" {
		todo.Status = StatusTodo
	}

	todo.ID = id
	todo.CreatedAt = existing.CreatedAt
	r.todos[id] = todo
	return todo, nil
}

func (r *InMemoryRepo) DeleteTodo(id int) error {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	if _, exists := r.todos[id]; !exists {
		return ErrTodoNotFound
	}
	delete(r.todos, id)
	return nil
}
