package main

import (
	"log"
	"net/http"
	"time"

	"green-api/internal/api"
	"green-api/internal/handlers"
)

func main() {
	client := api.NewClient()
	h := &handlers.Handler{
		Client: client,
	}

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", h.RenderIndex)

	http.HandleFunc("/api/proxy", h.ExecuteProxy)

	port := ":8080"
	log.Printf("Сервер запущен на http://localhost%s", port)

	server := &http.Server{
		Addr:         port,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 40 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
