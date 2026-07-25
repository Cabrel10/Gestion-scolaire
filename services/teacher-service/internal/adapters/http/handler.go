// Package http — adapter primaire (driving) : expose les usecases via HTTP/JSON.
// Contrat de réponse enveloppé { success, data, error } aligné sur la Gateway.
package http

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/Cabrel10/GestionScolaire/services/teacher-service/internal/usecases"
)

// Handler regroupe le routeur et le service applicatif.
type Handler struct {
	svc *usecases.TeacherService
	log *slog.Logger
}

// NewHandler construit l'adapter HTTP.
func NewHandler(svc *usecases.TeacherService, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// envelope est le contrat de réponse standard.
type envelope struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *apiError   `json:"error,omitempty"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, payload envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func ok(w http.ResponseWriter, data interface{}) {
	writeJSON(w, http.StatusOK, envelope{Success: true, Data: data})
}

func fail(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, envelope{Success: false, Error: &apiError{Code: code, Message: msg}})
}

// Router câble les routes (Go 1.22 method-in-pattern).
func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		ok(w, map[string]string{"status": "healthy", "service": "teacher-service"})
	})

	mux.HandleFunc("GET /api/teachers", func(w http.ResponseWriter, _ *http.Request) {
		teachers, err := h.svc.ListTeachers()
		if err != nil {
			fail(w, http.StatusInternalServerError, "REPO_ERROR", err.Error())
			return
		}
		ok(w, teachers)
	})

	mux.HandleFunc("GET /api/teachers/progression", func(w http.ResponseWriter, _ *http.Request) {
		progs, err := h.svc.ListProgressions()
		if err != nil {
			fail(w, http.StatusInternalServerError, "REPO_ERROR", err.Error())
			return
		}
		ok(w, progs)
	})

	mux.HandleFunc("GET /api/teachers/tardiness", func(w http.ResponseWriter, _ *http.Request) {
		logs, err := h.svc.ListTardiness()
		if err != nil {
			fail(w, http.StatusInternalServerError, "REPO_ERROR", err.Error())
			return
		}
		ok(w, logs)
	})

	mux.HandleFunc("GET /api/teachers/{id}", func(w http.ResponseWriter, r *http.Request) {
		t, err := h.svc.GetTeacher(r.PathValue("id"))
		if err != nil {
			fail(w, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		ok(w, t)
	})

	return h.recovery(h.cors(h.logging(mux)))
}

// --- Middlewares ---

func (h *Handler) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		h.log.Info("request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Duration("latency", time.Since(start)),
		)
	})
}

func (h *Handler) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				h.log.Error("panic recovered", slog.Any("error", rec))
				fail(w, http.StatusInternalServerError, "PANIC", "Erreur interne du serveur")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
