// teacher-service — point d'entrée (bootstrap DI de l'architecture hexagonale).
// Port 8087. Compose : storage (adapter) -> usecases -> http (adapter).
package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	httpadapter "github.com/Cabrel10/GestionScolaire/services/teacher-service/internal/adapters/http"
	"github.com/Cabrel10/GestionScolaire/services/teacher-service/internal/adapters/storage"
	"github.com/Cabrel10/GestionScolaire/services/teacher-service/internal/usecases"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// --- Composition Root : injection des dépendances ---
	store := storage.NewMemoryStore()
	svc := usecases.NewTeacherService(store, store, store)
	handler := httpadapter.NewHandler(svc, logger)

	port := env("PORT", "8087")
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler.Router(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	logger.Info("teacher-service démarré (hexagonal)", slog.String("port", port))
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("arrêt du serveur", slog.Any("error", err))
		os.Exit(1)
	}
}
