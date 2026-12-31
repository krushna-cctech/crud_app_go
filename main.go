package main

import (
	"log"
	"net/http"
	"os"
	"todo_std/internal"
)

func main() {
	databasePath := os.Getenv("TODO_DB_PATH")
	if databasePath == "" {
		databasePath = "todos.db"
	}

	// repo = internal.NewMemoryRepo(internal.InMemoryRepo)
	repo, err := internal.NewSQLiteRepo(databasePath)
	if err != nil {
		log.Fatal(err)
	}
	defer repo.Close()

	service := internal.NewService(repo)
	handler := internal.NewHandler(service)

	mux := http.NewServeMux()
	//what is mux? mux is a request multiplexer. It matches the URL of each incoming request against a list of registered patterns and calls the handler for the pattern that most closely matches the URL.

	mux.HandleFunc("POST /todos", handler.Create)
	mux.HandleFunc("GET /todos", handler.ReadAll)
	mux.HandleFunc("GET /todos/{id}", handler.Read)
	mux.HandleFunc("PUT /todos/{id}", handler.Update)
	mux.HandleFunc("DELETE /todos/{id}", handler.Delete)

	log.Print("port : 8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
