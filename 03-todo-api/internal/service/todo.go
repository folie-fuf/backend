package service

import (
    "errors"

    "todo-api/internal/models"
    "todo-api/internal/storage"
)

type TodoService struct {
    storage *storage.MemoryStorage
}

func NewTodoService(storage *storage.MemoryStorage) *TodoService {
    return &TodoService{
        storage: storage,
    }
}

func (s *TodoService) CreateTask(req models.CreateTaskRequest) models.Task {
    task := models.Task{
        Title:       req.Title,
        Description: req.Description,
        Completed:   false,
    }
    return s.storage.Create(task)
}

func (s *TodoService) GetTask(id string) (models.Task, error) {
    task, exists := s.storage.GetByID(id)
    if !exists {
        return models.Task{}, errors.New("task not found")
    }
    return task, nil
}

func (s *TodoService) GetAllTasks(query models.GetTasksQuery) models.TasksResponse {
    tasks, total := s.storage.GetAll(query)
    return models.TasksResponse{
        Tasks:  tasks,
        Total:  total,
        Limit:  query.Limit,
        Offset: query.Offset,
    }
}

func (s *TodoService) UpdateTask(id string, req models.UpdateTaskRequest) (models.Task, error) {
    updated := models.Task{}
    
    if req.Title != "" {
        updated.Title = req.Title
    }
    if req.Description != "" {
        updated.Description = req.Description
    }
    if req.Completed != nil {
        updated.Completed = *req.Completed
    }

    task, exists := s.storage.Update(id, updated)
    if !exists {
        return models.Task{}, errors.New("task not found")
    }
    return task, nil
}

func (s *TodoService) DeleteTask(id string) error {
    deleted := s.storage.Delete(id)
    if !deleted {
        return errors.New("task not found")
    }
    return nil
}

func (s *TodoService) CompleteTask(id string) (models.Task, error) {
    completed := true
    req := models.UpdateTaskRequest{
        Completed: &completed,
    }
    return s.UpdateTask(id, req)
}

func (s *TodoService) SearchTasks(query string) []models.Task {
    return s.storage.Search(query)
}