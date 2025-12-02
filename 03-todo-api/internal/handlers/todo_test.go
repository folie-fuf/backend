package handlers

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"

    "todo-api/internal/models"
    "todo-api/internal/service"
    "todo-api/internal/storage"
)

func setupRouter() *gin.Engine {
    storage := storage.NewMemoryStorage()
    todoService := service.NewTodoService(storage)
    todoHandler := NewTodoHandler(todoService)

    gin.SetMode(gin.TestMode)
    router := gin.Default()
    
    api := router.Group("/api/v1")
    {
        api.GET("/tasks", todoHandler.GetTasks)
        api.POST("/tasks", todoHandler.CreateTask)
        api.GET("/tasks/:id", todoHandler.GetTask)
        api.PUT("/tasks/:id", todoHandler.UpdateTask)
        api.DELETE("/tasks/:id", todoHandler.DeleteTask)
        api.PATCH("/tasks/:id/complete", todoHandler.CompleteTask)
    }

    return router
}

func TestCreateTaskHandler(t *testing.T) {
    router := setupRouter()

    // Тестируем успешное создание задачи
    task := models.CreateTaskRequest{
        Title:       "Test Task",
        Description: "Test Description",
    }
    body, _ := json.Marshal(task)
    
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusCreated, w.Code)
    
    var response models.Task
    json.Unmarshal(w.Body.Bytes(), &response)
    
    assert.Equal(t, task.Title, response.Title)
    assert.Equal(t, task.Description, response.Description)
    assert.False(t, response.Completed)
}

func TestCreateTaskHandler_Validation(t *testing.T) {
    router := setupRouter()

    // Тестируем создание задачи без заголовка
    task := models.CreateTaskRequest{
        Description: "Test Description",
    }
    body, _ := json.Marshal(task)
    
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetTasksHandler(t *testing.T) {
    router := setupRouter()

    // сначала создаем задачу
    task := models.CreateTaskRequest{Title: "Test Task"}
    body, _ := json.Marshal(task)
    
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    router.ServeHTTP(w, req)

    // Теперь получаем список задач
    w = httptest.NewRecorder()
    req, _ = http.NewRequest("GET", "/api/v1/tasks", nil)
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    
    var response models.TasksResponse
    json.Unmarshal(w.Body.Bytes(), &response)
    
    assert.True(t, len(response.Tasks) > 0)
    assert.Equal(t, 10, response.Limit) // значение по умолчанию
}

func TestGetTasksHandler_WithQueryParams(t *testing.T) {
    router := setupRouter()

    // Тестируем с параметрами запроса
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("GET", "/api/v1/tasks?limit=5&offset=0&sort_by=title&order=asc", nil)
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    
    var response models.TasksResponse
    json.Unmarshal(w.Body.Bytes(), &response)
    
    assert.Equal(t, 5, response.Limit)
    assert.Equal(t, 0, response.Offset)
}

func TestGetTaskHandler(t *testing.T) {
    router := setupRouter()

    // сначала создаем задачу
    task := models.CreateTaskRequest{Title: "Test Task"}
    body, _ := json.Marshal(task)
    
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    router.ServeHTTP(w, req)
    
    var createdTask models.Task
    json.Unmarshal(w.Body.Bytes(), &createdTask)

    // Теперь получаем задачу по ID
    w = httptest.NewRecorder()
    req, _ = http.NewRequest("GET", "/api/v1/tasks/"+createdTask.ID, nil)
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    
    var response models.Task
    json.Unmarshal(w.Body.Bytes(), &response)
    
    assert.Equal(t, createdTask.ID, response.ID)
    assert.Equal(t, createdTask.Title, response.Title)
}

func TestGetTaskHandler_InvalidID(t *testing.T) {
    router := setupRouter()

    // Тестируем с невалидным ID
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("GET", "/api/v1/tasks/invalid-uuid", nil)
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdateTaskHandler(t *testing.T) {
    router := setupRouter()

    // сначала создаем задачу
    task := models.CreateTaskRequest{Title: "Original Title"}
    body, _ := json.Marshal(task)
    
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    router.ServeHTTP(w, req)
    
    var createdTask models.Task
    json.Unmarshal(w.Body.Bytes(), &createdTask)

    // обновляем задачу
    updateReq := models.UpdateTaskRequest{
        Title:     "Updated Title",
        Completed: func() *bool { b := true; return &b }(),
    }
    body, _ = json.Marshal(updateReq)
    
    w = httptest.NewRecorder()
    req, _ = http.NewRequest("PUT", "/api/v1/tasks/"+createdTask.ID, bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    
    var response models.Task
    json.Unmarshal(w.Body.Bytes(), &response)
    
    assert.Equal(t, "Updated Title", response.Title)
    assert.True(t, response.Completed)
}

func TestDeleteTaskHandler(t *testing.T) {
    router := setupRouter()

    // сначала создаем задачу
    task := models.CreateTaskRequest{Title: "Task to delete"}
    body, _ := json.Marshal(task)
    
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    router.ServeHTTP(w, req)
    
    var createdTask models.Task
    json.Unmarshal(w.Body.Bytes(), &createdTask)

    // удаляем задачу
    w = httptest.NewRecorder()
    req, _ = http.NewRequest("DELETE", "/api/v1/tasks/"+createdTask.ID, nil)
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusNoContent, w.Code)

    // проверяем, что задача действительно удалена
    w = httptest.NewRecorder()
    req, _ = http.NewRequest("GET", "/api/v1/tasks/"+createdTask.ID, nil)
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestCompleteTaskHandler(t *testing.T) {
    router := setupRouter()

    // сначала создаем задачу
    task := models.CreateTaskRequest{Title: "Task to complete"}
    body, _ := json.Marshal(task)
    
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    router.ServeHTTP(w, req)
    
    var createdTask models.Task
    json.Unmarshal(w.Body.Bytes(), &createdTask)

    // отмечаем задачу выполненной
    w = httptest.NewRecorder()
    req, _ = http.NewRequest("PATCH", "/api/v1/tasks/"+createdTask.ID+"/complete", nil)
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    
    var response models.Task
    json.Unmarshal(w.Body.Bytes(), &response)
    
    assert.True(t, response.Completed)
}