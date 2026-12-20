package internal

type Repository interface {
	CreateTodo(todo Todo) (Todo, error)
	ReadTodo(id int) (Todo, error)
	ReadAllTodo(filter TodoFilter) ([]Todo, error)
	UpdateTodo(id int, todo Todo) (Todo, error)
	DeleteTodo(id int) error
}
