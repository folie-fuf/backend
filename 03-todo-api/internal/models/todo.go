package models

import "time"

type Task struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description,omitempty"`
    Completed   bool      `json:"completed"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type CreateTaskRequest struct {
    Title       string `json:"title"`
    Description string `json:"description,omitempty"`
}

type UpdateTaskRequest struct {
    Title       string `json:"title,omitempty"`
    Description string `json:"description,omitempty"`
    Completed   *bool  `json:"completed,omitempty"`
}

type TasksResponse struct {
    Tasks  []Task `json:"tasks"`
    Total  int    `json:"total"`
    Limit  int    `json:"limit"`
    Offset int    `json:"offset"`
}

// для получения задач с сортировкой
type GetTasksQuery struct {
    Limit     int    `form:"limit,default=10"`
    Offset    int    `form:"offset,default=0"`
    Completed *bool  `form:"completed"`
    SortBy    string `form:"sort_by,default=created_at"`
    Order     string `form:"order,default=desc"`
    Search    string `form:"search"`
}