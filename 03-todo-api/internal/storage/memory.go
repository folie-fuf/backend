package storage

import (
    "sort"
    "strings"
    "sync"
    "time"

    "github.com/google/uuid"
    "todo-api/internal/models"
)

type MemoryStorage struct {
    mu    sync.RWMutex
    tasks map[string]models.Task
}

func NewMemoryStorage() *MemoryStorage {
    return &MemoryStorage{
        tasks: make(map[string]models.Task),
    }
}

func (s *MemoryStorage) Create(task models.Task) models.Task {
    s.mu.Lock()
    defer s.mu.Unlock()

    task.ID = uuid.New().String()
    task.CreatedAt = time.Now()
    task.UpdatedAt = time.Now()

    s.tasks[task.ID] = task
    return task
}

func (s *MemoryStorage) GetByID(id string) (models.Task, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    task, exists := s.tasks[id]
    return task, exists
}

func (s *MemoryStorage) GetAll(query models.GetTasksQuery) ([]models.Task, int) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    // Собираем все задачи
    allTasks := make([]models.Task, 0, len(s.tasks))
    for _, task := range s.tasks {
        allTasks = append(allTasks, task)
    }

    // применяем поиск, если указан
    filteredTasks := allTasks
    if query.Search != "" {
        filteredTasks = s.searchTasks(allTasks, query.Search)
    }

    // применяем фильтр по статусу, если указан
    if query.Completed != nil {
        filteredTasks = s.filterByCompleted(filteredTasks, *query.Completed)
    }

    // применяем сортировку
    sortedTasks := s.sortTasks(filteredTasks, query.SortBy, query.Order)

    total := len(sortedTasks)

    // применяем пагинацию
    start := query.Offset
    if start > total {
        start = total
    }
    end := start + query.Limit
    if end > total {
        end = total
    }

    if start >= total {
        return []models.Task{}, total
    }

    return sortedTasks[start:end], total
}

func (s *MemoryStorage) Update(id string, updated models.Task) (models.Task, bool) {
    s.mu.Lock()
    defer s.mu.Unlock()

    existing, exists := s.tasks[id]
    if !exists {
        return models.Task{}, false
    }

    if updated.Title != "" {
        existing.Title = updated.Title
    }
    if updated.Description != "" {
        existing.Description = updated.Description
    }
    existing.Completed = updated.Completed
    existing.UpdatedAt = time.Now()

    s.tasks[id] = existing
    return existing, true
}

func (s *MemoryStorage) Delete(id string) bool {
    s.mu.Lock()
    defer s.mu.Unlock()

    _, exists := s.tasks[id]
    if exists {
        delete(s.tasks, id)
    }
    return exists
}

func (s *MemoryStorage) Search(query string) []models.Task {
    s.mu.RLock()
    defer s.mu.RUnlock()

    results := []models.Task{}
    for _, task := range s.tasks {
        if contains(task.Title, query) || contains(task.Description, query) {
            results = append(results, task)
        }
    }
    return results
}

// методы для фильтрации, поиска и сортировки

func (s *MemoryStorage) filterByCompleted(tasks []models.Task, completed bool) []models.Task {
    filtered := []models.Task{}
    for _, task := range tasks {
        if task.Completed == completed {
            filtered = append(filtered, task)
        }
    }
    return filtered
}

func (s *MemoryStorage) searchTasks(tasks []models.Task, query string) []models.Task {
    results := []models.Task{}
    lowerQuery := strings.ToLower(query)
    
    for _, task := range tasks {
        if strings.Contains(strings.ToLower(task.Title), lowerQuery) || 
           strings.Contains(strings.ToLower(task.Description), lowerQuery) {
            results = append(results, task)
        }
    }
    return results
}

func (s *MemoryStorage) sortTasks(tasks []models.Task, sortBy, order string) []models.Task {
    sorted := make([]models.Task, len(tasks))
    copy(sorted, tasks)

    sort.Slice(sorted, func(i, j int) bool {
        switch sortBy {
        case "created_at":
            if order == "asc" {
                return sorted[i].CreatedAt.Before(sorted[j].CreatedAt)
            }
            return sorted[i].CreatedAt.After(sorted[j].CreatedAt)
        case "updated_at":
            if order == "asc" {
                return sorted[i].UpdatedAt.Before(sorted[j].UpdatedAt)
            }
            return sorted[i].UpdatedAt.After(sorted[j].UpdatedAt)
        case "completed":
            if order == "asc" {
                return !sorted[i].Completed && sorted[j].Completed
            }
            return sorted[i].Completed && !sorted[j].Completed
        case "title":
            if order == "asc" {
                return sorted[i].Title < sorted[j].Title
            }
            return sorted[i].Title > sorted[j].Title
        default:
            // сортируем по дате создания (новые сначала)
            return sorted[i].CreatedAt.After(sorted[j].CreatedAt)
        }
    })
    return sorted
}

func contains(s, substr string) bool {
    if len(substr) > len(s) {
        return false
    }
    for i := 0; i <= len(s)-len(substr); i++ {
        if s[i:i+len(substr)] == substr {
            return true
        }
    }
    return false
}