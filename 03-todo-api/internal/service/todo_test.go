package service

import (
    "testing"
    "time"

    "todo-api/internal/models"
    "todo-api/internal/storage"
)

func TestTodoService_CreateTask(t *testing.T) {
    storage := storage.NewMemoryStorage()
    service := NewTodoService(storage)

    req := models.CreateTaskRequest{
        Title:       "Test Task",
        Description: "Test Description",
    }

    task := service.CreateTask(req)

    if task.Title != req.Title {
        t.Errorf("Expected title %s, got %s", req.Title, task.Title)
    }
    if task.Description != req.Description {
        t.Errorf("Expected description %s, got %s", req.Description, task.Description)
    }
    if task.Completed != false {
        t.Error("New task should not be completed")
    }
    if task.ID == "" {
        t.Error("Task should have ID")
    }
    if task.CreatedAt.IsZero() {
        t.Error("Task should have creation date")
    }
}

func TestTodoService_GetTask(t *testing.T) {
    storage := storage.NewMemoryStorage()
    service := NewTodoService(storage)

    // создаем задачу
    req := models.CreateTaskRequest{Title: "Test Task"}
    createdTask := service.CreateTask(req)

    // получаем задачу
    task, err := service.GetTask(createdTask.ID)
    if err != nil {
        t.Errorf("Unexpected error: %v", err)
    }
    if task.ID != createdTask.ID {
        t.Error("Retrieved task ID doesn't match")
    }

    // пытаемся получить несуществующую задачу
    _, err = service.GetTask("non-existent-id")
    if err == nil {
        t.Error("Expected error for non-existent task")
    }
}

func TestTodoService_GetAllTasks(t *testing.T) {
    storage := storage.NewMemoryStorage()
    service := NewTodoService(storage)

    // создаем несколько задач
    service.CreateTask(models.CreateTaskRequest{Title: "Task 1"})
    service.CreateTask(models.CreateTaskRequest{Title: "Task 2"})
    time.Sleep(1 * time.Millisecond) // Чтобы даты создания отличались
    service.CreateTask(models.CreateTaskRequest{Title: "Task 3"})

    // тестируем пагинацию
    query := models.GetTasksQuery{Limit: 2, Offset: 0}
    response := service.GetAllTasks(query)

    if len(response.Tasks) != 2 {
        t.Errorf("Expected 2 tasks, got %d", len(response.Tasks))
    }
    if response.Total < 3 {
        t.Errorf("Expected at least 3 total tasks, got %d", response.Total)
    }

    //  фильтр
    completed := true
    query = models.GetTasksQuery{Completed: &completed}
    response = service.GetAllTasks(query)
    
    // все новые задачи не выполнены, поэтому должно быть 0 выполненных
    if len(response.Tasks) != 0 {
        t.Errorf("Expected 0 completed tasks, got %d", len(response.Tasks))
    }

    // тестируем сортировку
    query = models.GetTasksQuery{SortBy: "title", Order: "asc"}
    response = service.GetAllTasks(query)
    
    if len(response.Tasks) > 1 && response.Tasks[0].Title > response.Tasks[1].Title {
        t.Error("Tasks should be sorted by title in ascending order")
    }
}

func TestTodoService_UpdateTask(t *testing.T) {
    storage := storage.NewMemoryStorage()
    service := NewTodoService(storage)

    // создаем задачу
    req := models.CreateTaskRequest{Title: "Original Title"}
    createdTask := service.CreateTask(req)

    // Обновляем задачу
    updateReq := models.UpdateTaskRequest{
        Title:     "Updated Title",
        Completed: func() *bool { b := true; return &b }(),
    }
    updatedTask, err := service.UpdateTask(createdTask.ID, updateReq)

    if err != nil {
        t.Errorf("Unexpected error: %v", err)
    }
    if updatedTask.Title != "Updated Title" {
        t.Errorf("Expected title 'Updated Title', got '%s'", updatedTask.Title)
    }
    if !updatedTask.Completed {
        t.Error("Task should be completed")
    }
    if updatedTask.UpdatedAt.Equal(createdTask.UpdatedAt) {
        t.Error("UpdatedAt should change after update")
    }

    // пытаемся обновить несуществующую задачу
    _, err = service.UpdateTask("non-existent-id", updateReq)
    if err == nil {
        t.Error("Expected error for non-existent task")
    }
}

func TestTodoService_DeleteTask(t *testing.T) {
    storage := storage.NewMemoryStorage()
    service := NewTodoService(storage)

    // создаем задачу
    req := models.CreateTaskRequest{Title: "Task to delete"}
    createdTask := service.CreateTask(req)

    // удаляем задачу
    err := service.DeleteTask(createdTask.ID)
    if err != nil {
        t.Errorf("Unexpected error: %v", err)
    }

    // проверяем, что задача удалена
    _, err = service.GetTask(createdTask.ID)
    if err == nil {
        t.Error("Task should be deleted")
    }

    // пытаемся удалить несуществующую задачу
    err = service.DeleteTask("non-existent-id")
    if err == nil {
        t.Error("Expected error for non-existent task")
    }
}

func TestTodoService_CompleteTask(t *testing.T) {
    storage := storage.NewMemoryStorage()
    service := NewTodoService(storage)

    // создаем задачу
    req := models.CreateTaskRequest{Title: "Task to complete"}
    createdTask := service.CreateTask(req)

    // отмечаем задачу выполненной
    completedTask, err := service.CompleteTask(createdTask.ID)
    if err != nil {
        t.Errorf("Unexpected error: %v", err)
    }
    if !completedTask.Completed {
        t.Error("Task should be completed")
    }

    // пытаемся отметить несуществующую задачу
    _, err = service.CompleteTask("non-existent-id")
    if err == nil {
        t.Error("Expected error for non-existent task")
    }
}
