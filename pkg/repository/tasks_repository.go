package repository

import (
	"errors"
	"github.com/google/uuid"
	"simple_web_storage_service/pkg/models"
	"time"
)

// иммитация бд(таски)
var TaskList []models.Task = []models.Task{
	models.Task{
		Title:       "Сделать домашку по го",
		IsDone:      false,
		CreatedDate: time.Now().Format(time.ANSIC),
		Id:          uuid.New().String()},
}

// получение всех тасок
func GetTaskList() []models.Task {
	return TaskList
}

// добавление таски в список
func AddTask(task models.Task) {
	TaskList = append(TaskList, task)
}

// получение таски по айди
func GetTaskById(id string) *models.Task {
	for _, task := range TaskList {
		if task.Id == id {
			return &task
		}
	}

	return nil
}

// обновление таски(update)
func UpdateTaskById(id string, updatedTask models.Task) (*models.Task, error) {
	for i, task := range TaskList {
		if task.Id == id {
			// защита от перезатирания Id
			updatedTask.Id = task.Id
			// в хранилище передаем на i положение вложенную новую модельку
			TaskList[i] = updatedTask
			return &TaskList[i], nil
		}
	}

	return nil, errors.New("task not found")
}

func GetTaskByID(id string) (*models.Task, error) {
	for i, task := range TaskList {
		if task.Id == id {
			return &TaskList[i], nil
		}
	}
	return nil, errors.New("task not found")
}
