package internal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestHandler() *Handler {
	repo := NewMemoryRepo()
	service := NewService(repo)
	return NewHandler(service)
}

func newTodoMux(handler *Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos", handler.Create)
	mux.HandleFunc("GET /todos", handler.ReadAll)
	mux.HandleFunc("GET /todos/{id}", handler.Read)
	mux.HandleFunc("PUT /todos/{id}", handler.Update)
	mux.HandleFunc("DELETE /todos/{id}", handler.Delete)
	return mux
}

func TestTodoHandlerCRUD(t *testing.T) {
	mux := newTodoMux(newTestHandler())

	createRequest := httptest.NewRequest(
		http.MethodPost,
		"/todos",
		strings.NewReader(`{"title":"Test todo","description":"Test description","status":"todo"}`),
	)
	createResponse := httptest.NewRecorder()
	mux.ServeHTTP(createResponse, createRequest)

	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST /todos status = %d, want %d; body = %s",
			createResponse.Code, http.StatusCreated, createResponse.Body.String())
	}

	var created Todo
	if err := json.NewDecoder(createResponse.Body).Decode(&created); err != nil {
		t.Fatalf("decode POST response: %v", err)
	}
	if created.ID != 1 {
		t.Errorf("POST /todos ID = %d, want 1", created.ID)
	}

	readRequest := httptest.NewRequest(http.MethodGet, "/todos/1", nil)
	readResponse := httptest.NewRecorder()
	mux.ServeHTTP(readResponse, readRequest)

	if readResponse.Code != http.StatusOK {
		t.Fatalf("GET /todos/1 status = %d, want %d", readResponse.Code, http.StatusOK)
	}

	updateRequest := httptest.NewRequest(
		http.MethodPut,
		"/todos/1",
		strings.NewReader(`{"title":"Updated todo","description":"Updated","status":"done"}`),
	)
	updateResponse := httptest.NewRecorder()
	mux.ServeHTTP(updateResponse, updateRequest)

	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PUT /todos/1 status = %d, want %d; body = %s",
			updateResponse.Code, http.StatusOK, updateResponse.Body.String())
	}

	var updated Todo
	if err := json.NewDecoder(updateResponse.Body).Decode(&updated); err != nil {
		t.Fatalf("decode PUT response: %v", err)
	}
	if updated.Title != "Updated todo" || updated.Status != StatusDone {
		t.Errorf("PUT /todos/1 returned %+v", updated)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Error("PUT /todos/1 changed CreatedAt")
	}

	readAllRequest := httptest.NewRequest(http.MethodGet, "/todos", nil)
	readAllResponse := httptest.NewRecorder()
	mux.ServeHTTP(readAllResponse, readAllRequest)

	if readAllResponse.Code != http.StatusOK {
		t.Fatalf("GET /todos status = %d, want %d", readAllResponse.Code, http.StatusOK)
	}
	var todos []Todo
	if err := json.NewDecoder(readAllResponse.Body).Decode(&todos); err != nil {
		t.Fatalf("decode GET /todos response: %v", err)
	}
	if len(todos) != 1 {
		t.Errorf("GET /todos length = %d, want 1", len(todos))
	}

	deleteRequest := httptest.NewRequest(http.MethodDelete, "/todos/1", nil)
	deleteResponse := httptest.NewRecorder()
	mux.ServeHTTP(deleteResponse, deleteRequest)

	if deleteResponse.Code != http.StatusNoContent {
		t.Errorf("DELETE /todos/1 status = %d, want %d", deleteResponse.Code, http.StatusNoContent)
	}

	readAfterDeleteRequest := httptest.NewRequest(http.MethodGet, "/todos/1", nil)
	readAfterDeleteResponse := httptest.NewRecorder()
	mux.ServeHTTP(readAfterDeleteResponse, readAfterDeleteRequest)

	if readAfterDeleteResponse.Code != http.StatusNotFound {
		t.Errorf("GET /todos/1 after delete status = %d, want %d",
			readAfterDeleteResponse.Code, http.StatusNotFound)
	}
}

func TestTodoHandlerRejectsInvalidCreateAndID(t *testing.T) {
	mux := newTodoMux(newTestHandler())

	invalidCreateRequest := httptest.NewRequest(
		http.MethodPost,
		"/todos",
		strings.NewReader(`{"description":"Missing title"}`),
	)
	invalidCreateResponse := httptest.NewRecorder()
	mux.ServeHTTP(invalidCreateResponse, invalidCreateRequest)

	if invalidCreateResponse.Code != http.StatusBadRequest {
		t.Errorf("invalid POST /todos status = %d, want %d",
			invalidCreateResponse.Code, http.StatusBadRequest)
	}

	invalidIDRequest := httptest.NewRequest(http.MethodGet, "/todos/not-a-number", nil)
	invalidIDResponse := httptest.NewRecorder()
	mux.ServeHTTP(invalidIDResponse, invalidIDRequest)

	if invalidIDResponse.Code != http.StatusBadRequest {
		t.Errorf("GET /todos/not-a-number status = %d, want %d",
			invalidIDResponse.Code, http.StatusBadRequest)
	}
}

func TestTodoHandlerFiltersReadAll(t *testing.T) {
	mux := newTodoMux(newTestHandler())

	for _, body := range []string{
		`{"title":"Buy milk","description":"Groceries","status":"todo"}`,
		`{"title":"Finish report","description":"Work","status":"done"}`,
		`{"title":"Buy bread","description":"Groceries","status":"todo"}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(body))
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusCreated {
			t.Fatalf("POST /todos status = %d, want %d", response.Code, http.StatusCreated)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/todos?status=todo&title=buy", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("filtered GET /todos status = %d, want %d", response.Code, http.StatusOK)
	}
	var todos []Todo
	if err := json.NewDecoder(response.Body).Decode(&todos); err != nil {
		t.Fatalf("decode filtered response: %v", err)
	}
	if len(todos) != 2 {
		t.Fatalf("filtered GET /todos length = %d, want 2", len(todos))
	}
	if todos[0].Title != "Buy milk" || todos[1].Title != "Buy bread" {
		t.Errorf("filtered GET /todos titles = %q, %q", todos[0].Title, todos[1].Title)
	}

	invalidStatusRequest := httptest.NewRequest(http.MethodGet, "/todos?status=unknown", nil)
	invalidStatusResponse := httptest.NewRecorder()
	mux.ServeHTTP(invalidStatusResponse, invalidStatusRequest)
	if invalidStatusResponse.Code != http.StatusBadRequest {
		t.Errorf("invalid status GET /todos status = %d, want %d",
			invalidStatusResponse.Code, http.StatusBadRequest)
	}
}

func TestTodoHandlerPaginatesReadAll(t *testing.T) {
	mux := newTodoMux(newTestHandler())

	for i := 1; i <= 3; i++ {
		request := httptest.NewRequest(
			http.MethodPost,
			"/todos",
			strings.NewReader(`{"title":"Todo","description":"Pagination"}`),
		)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusCreated {
			t.Fatalf("POST /todos status = %d, want %d", response.Code, http.StatusCreated)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/todos?limit=1&offset=1", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("paginated GET /todos status = %d, want %d", response.Code, http.StatusOK)
	}
	var todos []Todo
	if err := json.NewDecoder(response.Body).Decode(&todos); err != nil {
		t.Fatalf("decode paginated response: %v", err)
	}
	if len(todos) != 1 {
		t.Fatalf("paginated GET /todos length = %d, want 1", len(todos))
	}
	if todos[0].ID != 2 {
		t.Errorf("paginated GET /todos ID = %d, want 2", todos[0].ID)
	}

	invalidRequest := httptest.NewRequest(http.MethodGet, "/todos?limit=101&offset=-1", nil)
	invalidResponse := httptest.NewRecorder()
	mux.ServeHTTP(invalidResponse, invalidRequest)
	if invalidResponse.Code != http.StatusBadRequest {
		t.Errorf("invalid pagination status = %d, want %d", invalidResponse.Code, http.StatusBadRequest)
	}
}
