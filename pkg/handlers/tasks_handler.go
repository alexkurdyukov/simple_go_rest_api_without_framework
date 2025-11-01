package handlers

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"net/http"
	"simple_web_storage_service/pkg/models"
	"simple_web_storage_service/pkg/repository"
	"simple_web_storage_service/pkg/service"
	"time"
)

// свич (иммитация роутера)
func TasksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		GetTasks(w, r)
	case http.MethodPost:
		AddTask(w, r)
	case http.MethodPut:
		UpdateTask(w, r)
	}
}

func GetTasks(w http.ResponseWriter, r *http.Request) {
	tasks := repository.GetTaskList()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(tasks)
}

func AddTask(w http.ResponseWriter, r *http.Request) {
	body := r.Body

	// то как приходит в бади json
	var request struct {
		Title  string `json: title`
		IsDone bool   `json: is_done`
	}

	// декодируем и кладем в переменную request результат декодирования
	err := json.NewDecoder(body).Decode(&request)
	fmt.Println(request)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
	}

	if request.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	newTask := models.Task{
		Title:       request.Title,
		Id:          uuid.New().String(),
		IsDone:      request.IsDone,
		CreatedDate: time.Now().Format(time.RFC3339),
	}

	repository.AddTask(newTask)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTask)
}

type UpdateTaskRequest struct {
	Title  string `json:"title,omitempty"`
	IsDone *bool  `json:"is_done,omitempty"`
}

func UpdateTask(w http.ResponseWriter, r *http.Request) {
	taskID := service.ExtractTaskID(r.URL.Path)
	if taskID == "" {
		http.Error(w, "Task ID is required", http.StatusBadRequest)
		return
	}

	var req UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	// Валидация
	if req.Title == "" && req.IsDone == nil {
		http.Error(w, "No fields to update", http.StatusBadRequest)
		return
	}

	// Получаем существующую задачу
	existingTask, err := repository.GetTaskByID(taskID)
	if err != nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	// Создаем обновленную задачу
	updatedTask := *existingTask
	if req.Title != "" {
		updatedTask.Title = req.Title
	}
	if req.IsDone != nil {
		updatedTask.IsDone = *req.IsDone
	}

	// Сохраняем обновления
	result, err := repository.UpdateTaskById(taskID, updatedTask)
	if err != nil {
		http.Error(w, "Failed to update task", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
