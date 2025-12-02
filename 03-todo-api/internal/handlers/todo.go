package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"

    "todo-api/internal/models"
    "todo-api/internal/service"
)

type TodoHandler struct {
    service *service.TodoService
}

func NewTodoHandler(service *service.TodoService) *TodoHandler {
    return &TodoHandler{
        service: service,
    }
}

// GetTasks возвращает задачи с пагинацией, фильтрацией, поиском и сортировкой
func (h *TodoHandler) GetTasks(c *gin.Context) {
    var query models.GetTasksQuery
    
    // Bind автоматически парсит query параметры в структуру
    if err := c.ShouldBindQuery(&query); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query parameters"})
        return
    }

    //валидация параметров сортировки
    if query.SortBy != "" && !isValidSortField(query.SortBy) {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sort field"})
        return
    }
    if query.Order != "" && query.Order != "asc" && query.Order != "desc" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "order must be 'asc' or 'desc'"})
        return
    }

    response := h.service.GetAllTasks(query)
    c.JSON(http.StatusOK, response)
}

// GetTask возвращает задачу по ID
func (h *TodoHandler) GetTask(c *gin.Context) {
    id := c.Param("id")
    
    if _, err := uuid.Parse(id); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
        return
    }

    task, err := h.service.GetTask(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, task)
}

// CreateTask создает новую задачу
func (h *TodoHandler) CreateTask(c *gin.Context) {
    var req models.CreateTaskRequest
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
        return
    }

    if req.Title == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
        return
    }
    if len(req.Title) > 200 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "title too long"})
        return
    }

    task := h.service.CreateTask(req)
    c.JSON(http.StatusCreated, task)
}

// UpdateTask обновляет задачу
func (h *TodoHandler) UpdateTask(c *gin.Context) {
    id := c.Param("id")
    
    if _, err := uuid.Parse(id); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
        return
    }

    var req models.UpdateTaskRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
        return
    }

    if req.Title != "" && len(req.Title) > 200 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "title too long"})
        return
    }

    task, err := h.service.UpdateTask(id, req)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, task)
}

// DeleteTask удаляет задачу
func (h *TodoHandler) DeleteTask(c *gin.Context) {
    id := c.Param("id")
    
    if _, err := uuid.Parse(id); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
        return
    }

    err := h.service.DeleteTask(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }

    c.Status(http.StatusNoContent)
}

// CompleteTask отмечает задачу выполненной
func (h *TodoHandler) CompleteTask(c *gin.Context) {
    id := c.Param("id")
    
    if _, err := uuid.Parse(id); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
        return
    }

    task, err := h.service.CompleteTask(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, task)
}

// SearchTasks ищет задачи (устаревший метод, теперь поиск в GetTasks)
func (h *TodoHandler) SearchTasks(c *gin.Context) {
    query := c.Query("q")
    if query == "" {
        c.JSON(http.StatusOK, []models.Task{})
        return
    }

    tasks := h.service.SearchTasks(query)
    c.JSON(http.StatusOK, tasks)
}

// для валидации полей сортировки
func isValidSortField(field string) bool {
    validFields := map[string]bool{
        "created_at": true,
        "updated_at": true,
        "completed":  true,
        "title":      true,
    }
    return validFields[field]
}