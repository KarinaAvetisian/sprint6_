package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type APIServer struct {
	Logger *log.Logger
	Server *http.Server
}

func New(logger *log.Logger) *APIServer {

	router := http.NewServeMux()
	router.HandleFunc("/", handlers.Index)
	router.HandleFunc("/upload", handlers.Upload)

	// Создаем экземпляр http.Server с указанными настройками
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// Возвращаем структуру
	return &APIServer{
		Logger: logger,
		Server: srv,
	}
}
func (s *APIServer) Start() error {
	return s.Server.ListenAndServe()
}
