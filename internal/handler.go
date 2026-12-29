package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

type Handler struct {
	service Service
}

const (
	defaultTodoLimit = 20
	maxTodoLimit     = 100
)

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: *service,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var requestBody Todo

	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		log.Printf("invalid request body: %v", err)
		http.Error(w, "Invalid Request body", http.StatusBadRequest)
		return
	}

	todo, err := h.service.Create(requestBody)

	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, todo)
}

func (h *Handler) Read(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid todo id", http.StatusBadRequest)
		return
	}

	todo, err := h.service.Read(id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, todo)
}

func (h *Handler) ReadAll(w http.ResponseWriter, r *http.Request) {
	filter, err := parseTodoFilter(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	todos, err := h.service.ReadAll(filter)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, todos)
}

func parseTodoFilter(r *http.Request) (TodoFilter, error) {
	query := r.URL.Query()
	filter := TodoFilter{
		Title:  query.Get("title"),
		Limit:  defaultTodoLimit,
		Offset: 0,
	}

	if status := query.Get("status"); status != "" {
		filter.Status = Status(status)
		if filter.Status != StatusTodo &&
			filter.Status != StatusInProgress &&
			filter.Status != StatusDone {
			return TodoFilter{}, fmt.Errorf("invalid todo status")
		}
	}

	if limitValue := query.Get("limit"); limitValue != "" {
		limit, err := strconv.Atoi(limitValue)
		if err != nil || limit < 1 || limit > maxTodoLimit {
			return TodoFilter{}, fmt.Errorf("limit must be between 1 and %d", maxTodoLimit)
		}
		filter.Limit = limit
	}

	if offsetValue := query.Get("offset"); offsetValue != "" {
		offset, err := strconv.Atoi(offsetValue)
		if err != nil || offset < 0 {
			return TodoFilter{}, fmt.Errorf("offset must be a non-negative integer")
		}
		filter.Offset = offset
	}

	return filter, nil
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid todo id", http.StatusBadRequest)
		return
	}

	var requestBody Todo
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid Request body", http.StatusBadRequest)
		return
	}
	requestBody.ID = id

	todo, err := h.service.Update(requestBody)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, todo)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid todo id", http.StatusBadRequest)
		return
	}

	if err := h.service.Delete(id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrTodoNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrInvalidTodo):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		log.Printf("handler error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
