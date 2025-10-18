package main

import (
	"log"
	"net/http"
	"os"

	"ExamprojectYA/pkg/api"
	"ExamprojectYA/pkg/db"
)

func main() {
	// Инициализация базы данных
	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatalf("Ошибка инициализации базы данных: %v", err)
	}
	// Гарантирует закрытие соединения при завершении работы
	defer db.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	webDir := "./web"

	api.Init()

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Printf("Сервер запущен, порт %s\n", port)
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatalf("Ошибка запуска сервера %v", err)
	}
}
