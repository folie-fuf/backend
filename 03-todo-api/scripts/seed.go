package main

import (
	"fmt"
	"todo-api/internal/models"
	"todo-api/internal/storage"
)

func main() {
	storage := storage.NewMemoryStorage()

	tasks := []models.CreateTaskRequest{
		{Title: "Купить продукты", Description: "Молоко, хлеб, яйца"},
		{Title: "Сделать домашку", Description: "Математика и программирование"},
		{Title: "Почитать книгу", Description: "Прочитать 30 страниц"},
		{Title: "Позвонить другу", Description: "Обсудить проекты"},
		{Title: "Убраться дома", Description: "Пропылесосить и помыть полы"},
		{Title: "Заняться спортом", Description: "Бег или зал"},
		{Title: "Изучить английский", Description: "Новые слова и грамматика"},
		{Title: "Написать код", Description: "Практика программирования"},
		{Title: "Посмотреть фильм", Description: "Новый фильм в кино"},
		{Title: "Сходить в магазин", Description: "Купить одежду"},
		{Title: "Встретиться с коллегами", Description: "Обсудить работу"},
		{Title: "Починить компьютер", Description: "Установить программы"},
		{Title: "Заплатить за интернет", Description: "Оплатить счет"},
		{Title: "Записаться к врачу", Description: "Профосмотр"},
		{Title: "Сделать резервную копию", Description: "Бэкап данных"},
	}

	for i, task := range tasks {
		storage.Create(models.Task{
			Title:       task.Title,
			Description: task.Description,
			Completed:   i%3 == 0,
		})
	}

	fmt.Printf("✅ Добавлено %d тестовых задач\n", len(tasks))
}
