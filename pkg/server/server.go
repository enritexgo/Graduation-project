package server

import (
	"Graduation-project/pkg/api"
	"Graduation-project/tests"
	"log"
	"net/http"
	"os"
	"strconv"
)

// Run запускает сервер.
// Порт сервера берется из переменной окружения TODO_PORT.
// Если она не задана, то используется значение по умолчанию из tests.Port.
func Run() {
	Port := os.Getenv("TODO_PORT")

	if Port == "" {
		Port = strconv.Itoa(tests.Port)
	}
	api.Init()
	http.Handle("/", http.FileServer(http.Dir("./web")))
	log.Printf("Server starting on http://localhost:%s", Port)
	if err := http.ListenAndServe(":"+Port, nil); err != nil {
		log.Fatal("Starting server failed: ", err)
	}
}
