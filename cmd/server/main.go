package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tasks-api/internal/handlers"
	"tasks-api/internal/memory"
	"tasks-api/internal/models"
	"tasks-api/internal/storage"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] %s %s", r.RemoteAddr, r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	f := false
	t := true

	tasks := []models.Task{
		{ID: 1, Title: "Learn Go", Done: &f},
		{ID: 2, Title: "Wash the dishes", Done: &t},
	}
	// TODO: подключите конкретную реализацию (in‑memory) интерфейса Storage
	var store storage.Storage = memory.New(tasks) // реализуйте сами

	h := handlers.New(store)
	// TODO: check headers
	// TODO: create documentation
	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", h.TasksCollection) // GET, POST
	mux.HandleFunc("/tasks/", h.TaskItem)       // GET, PUT, DELETE

	tasksHandler := loggingMiddleware(mux)

    server := &http.Server{
        Addr: ":8080",
        Handler: tasksHandler,
    }

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGTSTP)
		<-sigChan

		shutdownCtx, shutdownRelease := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownRelease()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Fatalf("HTTP shutdown error: %v", err)
		}
	}()

	log.Println("server listening on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
