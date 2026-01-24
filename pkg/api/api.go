package api

import (
	"net/http"
)

// Init инициализирует обработчики API
func Init() {
	http.HandleFunc("/api/signin", SigninHandler) // публичный вход

	// Все остальные через AuthMiddleware
	http.HandleFunc("/api/task", AuthMiddleware(taskHandler))
	http.HandleFunc("/api/task/done", AuthMiddleware(DoneTaskHandler))
	http.HandleFunc("/api/tasks", AuthMiddleware(tasksHandler))
	http.HandleFunc("/api/nextdate", AuthMiddleware(nextDayHandler))
}

// taskHandler обрабатывает различные HTTP-методы для /api/task
func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		GetTaskHandler(w, r)
	case http.MethodDelete:
		DeleteTaskHandler(w, r)
	case http.MethodPut:
		UpdateTaskHandler(w, r)
	case http.MethodPost:
		AddTaskHandler(w, r)
	default:
		http.Error(w, `{"error":"Метод не поддерживается"}`, http.StatusMethodNotAllowed)
	}
}
