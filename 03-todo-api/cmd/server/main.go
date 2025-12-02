package main

import (
	"flag"
	"log"

	"github.com/gin-gonic/gin"
	"todo-api/internal/handlers"
	"todo-api/internal/models"
	"todo-api/internal/service"
	"todo-api/internal/storage"
)

var port string

func main() {
	flag.StringVar(&port, "p", "8080", "port for the server")
	flag.Parse()

	storage := storage.NewMemoryStorage()
	todoService := service.NewTodoService(storage)
	todoHandler := handlers.NewTodoHandler(todoService)

	addSampleTasks(storage)

	router := gin.Default()

	api := router.Group("/api/v1")
	{
		api.GET("/tasks", todoHandler.GetTasks)
		api.POST("/tasks", todoHandler.CreateTask)
		api.GET("/tasks/search", todoHandler.SearchTasks)
		api.GET("/tasks/:id", todoHandler.GetTask)
		api.PUT("/tasks/:id", todoHandler.UpdateTask)
		api.DELETE("/tasks/:id", todoHandler.DeleteTask)
		api.PATCH("/tasks/:id/complete", todoHandler.CompleteTask)
	}

	log.Printf("Server started on port %s", port)
	router.Run(":" + port)
}

func addSampleTasks(s *storage.MemoryStorage) {
	tasks := []struct {
		title string
		desc  string
		done  bool
	}{
		{"Изучить Go", "Пройти курс по Go", false},
		{"Написать API", "Создать REST API для задач", false},
		{"Протестировать код", "Проверить работу приложения", true},
		{"Документировать API", "Написать документацию", false},
		{"Изучить Gin", "Разобраться с фреймворком", true},
		{"Реализовать пагинацию", "Добавить limit и offset", false},
		{"Добавить фильтрацию", "Фильтрация по статусу", true},
		{"Реализовать поиск", "Поиск по заголовку и описанию", false},
		{"Настроить Swagger", "Добавить документацию", false},
		{"Написать тесты", "Unit-тесты для обработчиков", true},
	}

	for _, t := range tasks {
		s.Create(models.Task{
			Title:       t.title,
			Description: t.desc,
			Completed:   t.done,
		})
	}
}