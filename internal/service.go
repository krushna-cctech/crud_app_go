package internal

type Service struct {
	repo Repository
}

type ServiceInterfaces interface {
	Create(todo Todo) (Todo, error)
	Read(id int) (Todo, error)
	ReadAll(filter TodoFilter) (TodoPage, error)
	Update(todo Todo) (Todo, error)
	Delete(id int) error
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Create(todo Todo) (Todo, error) {
	return s.repo.CreateTodo(todo)
}

func (s *Service) Read(id int) (Todo, error) {
	return s.repo.ReadTodo(id)
}

func (s *Service) ReadAll(filter TodoFilter) (TodoPage, error) {
	return s.repo.ReadAllTodo(filter)
}

func (s *Service) Update(todo Todo) (Todo, error) {
	return s.repo.UpdateTodo(todo.ID, todo)
}

func (s *Service) Delete(id int) error {
	return s.repo.DeleteTodo(id)
}
