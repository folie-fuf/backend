go run cmd/server/main.go -p 8080

go run scripts/seed.go


  # Запуск всех тестов
go test ./...

# Запуск тестов с подробным выводом
go test -v ./...

# Запуск тестов конкретного пакета
go test -v ./internal/service
go test -v ./internal/handlers


curl "http://localhost:8080/api/v1/tasks?sort_by=created_at&order=desc"

curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "Новая задача", "description": "Описание"}'

curl "http://localhost:8080/api/v1/tasks?completed=true"

curl -X PUT http://localhost:8080/api/v1/tasks/{id} \
  -H "Content-Type: application/json" \
  -d '{"title": "Обновленный заголовок", "completed": true}'