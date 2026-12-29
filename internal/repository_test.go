package internal

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestInMemoryRepositoryCRUD(t *testing.T) {
	repo := NewMemoryRepo()

	created, err := repo.CreateTodo(Todo{
		Title:       "First todo",
		Description: "Test repository",
	})
	if err != nil {
		t.Fatalf("CreateTodo() error = %v", err)
	}
	if created.ID != 1 {
		t.Errorf("CreateTodo() ID = %d, want 1", created.ID)
	}
	if created.Status != StatusTodo {
		t.Errorf("CreateTodo() Status = %q, want %q", created.Status, StatusTodo)
	}
	if created.CreatedAt.IsZero() {
		t.Error("CreateTodo() did not set CreatedAt")
	}

	read, err := repo.ReadTodo(created.ID)
	if err != nil {
		t.Fatalf("ReadTodo() error = %v", err)
	}
	if read.Title != created.Title {
		t.Errorf("ReadTodo() Title = %q, want %q", read.Title, created.Title)
	}

	all, err := repo.ReadAllTodo(TodoFilter{})
	if err != nil {
		t.Fatalf("ReadAllTodo() error = %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("ReadAllTodo() length = %d, want 1", len(all))
	}

	updated, err := repo.UpdateTodo(created.ID, Todo{
		Title:       "Updated todo",
		Description: "Updated",
		Status:      StatusDone,
	})
	if err != nil {
		t.Fatalf("UpdateTodo() error = %v", err)
	}
	if updated.Title != "Updated todo" {
		t.Errorf("UpdateTodo() Title = %q, want %q", updated.Title, "Updated todo")
	}
	if updated.Status != StatusDone {
		t.Errorf("UpdateTodo() Status = %q, want %q", updated.Status, StatusDone)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Error("UpdateTodo() changed CreatedAt")
	}

	if err := repo.DeleteTodo(created.ID); err != nil {
		t.Fatalf("DeleteTodo() error = %v", err)
	}

	if _, err := repo.ReadTodo(created.ID); !errors.Is(err, ErrTodoNotFound) {
		t.Errorf("ReadTodo() after delete error = %v, want ErrTodoNotFound", err)
	}
}

func TestTodoRepositoryOffsetPagination(t *testing.T) {
	repositories := map[string]Repository{
		"memory": NewMemoryRepo(),
	}

	sqliteRepo, err := NewSQLiteRepo(filepath.Join(t.TempDir(), "todos.db"))
	if err != nil {
		t.Fatalf("NewSQLiteRepo() error = %v", err)
	}
	defer sqliteRepo.Close()
	repositories["sqlite"] = sqliteRepo

	for name, repo := range repositories {
		t.Run(name, func(t *testing.T) {
			for i := 1; i <= 5; i++ {
				if _, err := repo.CreateTodo(Todo{Title: "Todo"}); err != nil {
					t.Fatalf("CreateTodo() error = %v", err)
				}
			}

			page, err := repo.ReadAllTodo(TodoFilter{Limit: 2, Offset: 1})
			if err != nil {
				t.Fatalf("ReadAllTodo() error = %v", err)
			}
			if len(page) != 2 {
				t.Fatalf("ReadAllTodo() length = %d, want 2", len(page))
			}
			if page[0].ID != 2 || page[1].ID != 3 {
				t.Errorf("ReadAllTodo() IDs = %d, %d; want 2, 3", page[0].ID, page[1].ID)
			}
		})
	}
}

func TestInMemoryRepositoryValidationAndNotFound(t *testing.T) {
	repo := NewMemoryRepo()

	_, createErr := repo.CreateTodo(Todo{})
	if !errors.Is(createErr, ErrInvalidTodo) {
		t.Errorf("CreateTodo() error = %v, want ErrInvalidTodo", createErr)
	}

	if _, err := repo.ReadTodo(99); !errors.Is(err, ErrTodoNotFound) {
		t.Errorf("ReadTodo() error = %v, want ErrTodoNotFound", err)
	}

	missingTodo := Todo{Title: "Missing"}
	_, updateErr := repo.UpdateTodo(99, missingTodo)
	if !errors.Is(updateErr, ErrTodoNotFound) {
		t.Errorf("UpdateTodo() error = %v, want ErrTodoNotFound", updateErr)
	}

	deleteErr := repo.DeleteTodo(99)
	if !errors.Is(deleteErr, ErrTodoNotFound) {
		t.Errorf("DeleteTodo() error = %v, want ErrTodoNotFound", deleteErr)
	}
}

func TestSQLiteRepositoryCRUD(t *testing.T) {
	repo, err := NewSQLiteRepo(filepath.Join(t.TempDir(), "todos.db"))
	if err != nil {
		t.Fatalf("NewSQLiteRepo() error = %v", err)
	}
	defer repo.Close()

	created, err := repo.CreateTodo(Todo{
		Title:       "SQLite todo",
		Description: "Persisted",
	})
	if err != nil {
		t.Fatalf("CreateTodo() error = %v", err)
	}
	if created.ID != 1 {
		t.Errorf("CreateTodo() ID = %d, want 1", created.ID)
	}
	if created.Status != StatusTodo {
		t.Errorf("CreateTodo() Status = %q, want %q", created.Status, StatusTodo)
	}

	read, err := repo.ReadTodo(created.ID)
	if err != nil {
		t.Fatalf("ReadTodo() error = %v", err)
	}
	if read.Title != created.Title {
		t.Errorf("ReadTodo() Title = %q, want %q", read.Title, created.Title)
	}

	updated, err := repo.UpdateTodo(created.ID, Todo{
		Title:       "Updated SQLite todo",
		Description: "Updated",
		Status:      StatusDone,
	})
	if err != nil {
		t.Fatalf("UpdateTodo() error = %v", err)
	}
	if updated.Title != "Updated SQLite todo" || updated.Status != StatusDone {
		t.Errorf("UpdateTodo() returned %+v", updated)
	}

	all, err := repo.ReadAllTodo(TodoFilter{})
	if err != nil {
		t.Fatalf("ReadAllTodo() error = %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("ReadAllTodo() length = %d, want 1", len(all))
	}

	if err := repo.DeleteTodo(created.ID); err != nil {
		t.Fatalf("DeleteTodo() error = %v", err)
	}
	if _, err := repo.ReadTodo(created.ID); !errors.Is(err, ErrTodoNotFound) {
		t.Errorf("ReadTodo() after delete error = %v, want ErrTodoNotFound", err)
	}
}
