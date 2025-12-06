package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/rizwanali02/students-api/internal/config"
	"github.com/rizwanali02/students-api/internal/http/handlers/student"
	"github.com/rizwanali02/students-api/internal/storage/sqlite"
)

func main() {
	// Load configuration
	// go run cmd/students-api/main.go -config config/local.yaml
	cfg := config.MustLoad()

	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("storage initialized", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	router := http.NewServeMux()

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Welcome to Students API"))
	})
	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
	router.HandleFunc("GET /api/students/", student.GetList(storage))
	router.HandleFunc("PUT /api/students/{id}", student.UpdateStd(storage))
	router.HandleFunc("DELETE /api/students/{id}", student.DeleteStd(storage))

	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}
	slog.Info(color.GreenString("Server Started..."), slog.String("address", cfg.Addr))
	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal(color.RedString("Failed to start server"))
		}
	}()

	<-done

	slog.Info(color.RedString("shutting down the server"))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Info(color.CyanString("failed to showdown server"), slog.String("error", err.Error()))
	}

	slog.Info(color.RedString("server shutdown successfuly.."))

}
