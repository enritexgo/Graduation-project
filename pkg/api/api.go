package api

import (
	"net/http"
)

// Init регистрирует обработчики API
func Init() {
	http.HandleFunc("/api/signin", signinHandler)
	http.HandleFunc("/api/nextdate", NextDateHandler)
	http.HandleFunc("/api/task", authMiddleware(taskHandler))
	http.HandleFunc("/api/tasks", authMiddleware(TasksHandler))
	http.HandleFunc("/api/task/done", authMiddleware(taskDoneHandler))
}

// taskHandler обрабатывает запросы по адресу /api/task и /api/tasks
func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		putTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		http.Error(w, "method is specified incorrectly", http.StatusMethodNotAllowed)
	}
}
