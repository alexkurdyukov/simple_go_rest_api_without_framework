package main

import (
	"log"
	"net/http"
	"simple_web_storage_service/pkg/handlers"
)

const baseApiUrl = "localhost:8080"

func main() {
	http.HandleFunc("/health", handlers.HealthHandler)
	http.HandleFunc("/tasks", handlers.TasksHandler)

	err := http.ListenAndServe(baseApiUrl, nil)

	if err != nil {
		log.Fatal(err)
	}
}
