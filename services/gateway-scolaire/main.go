// MAPNET / GESTION SCOLAIRE
// Passerelle unique (reverse-proxy) servant le dashboard et routant les API.
// Repository: github.com/princemabs/SchoolManagement

package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

func env(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// withCORS ajoute les en-têtes CORS (le frontend Next.js appelle la Gateway
// en cross-origin depuis le port 8082).
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func mustProxy(rawURL, name string) *httputil.ReverseProxy {
	u, err := url.Parse(rawURL)
	if err != nil {
		log.Fatalf("Échec de parsing de l'URL %s : %v", name, err)
	}
	return httputil.NewSingleHostReverseProxy(u)
}

func main() {
	port := env("PORT", "8081")
	studentServiceTarget := env("STUDENT_SERVICE_URL", "http://localhost:8085")
	gradeServiceTarget := env("GRADE_SERVICE_URL", "http://localhost:8086")
	teacherServiceTarget := env("TEACHER_SERVICE_URL", "http://localhost:8087")
	analyticsServiceTarget := env("ANALYTICS_SERVICE_URL", "http://localhost:8088")
	staticDir := env("STATIC_DIR", "./static")

	studentProxy := mustProxy(studentServiceTarget, "student-service")
	gradeProxy := mustProxy(gradeServiceTarget, "grade-service")
	teacherProxy := mustProxy(teacherServiceTarget, "teacher-service")
	analyticsProxy := mustProxy(analyticsServiceTarget, "analytics-service")

	mux := http.NewServeMux()

	// Routage des requêtes API vers les microservices respectifs (découpage métier)
	mux.HandleFunc("/api/students", func(w http.ResponseWriter, r *http.Request) {
		studentProxy.ServeHTTP(w, r)
	})
	mux.HandleFunc("/api/students/", func(w http.ResponseWriter, r *http.Request) {
		studentProxy.ServeHTTP(w, r)
	})
	mux.HandleFunc("/api/grades", func(w http.ResponseWriter, r *http.Request) {
		gradeProxy.ServeHTTP(w, r)
	})
	mux.HandleFunc("/api/grades/", func(w http.ResponseWriter, r *http.Request) {
		gradeProxy.ServeHTTP(w, r)
	})

	// teacher-service (port 8087) : enseignants, progression, retards.
	mux.HandleFunc("/api/teachers", func(w http.ResponseWriter, r *http.Request) {
		teacherProxy.ServeHTTP(w, r)
	})
	mux.HandleFunc("/api/teachers/", func(w http.ResponseWriter, r *http.Request) {
		teacherProxy.ServeHTTP(w, r)
	})

	// analytics-service (port 8088) : ACP + K-Means + ADL (Python FastAPI).
	mux.HandleFunc("/api/analytics/", func(w http.ResponseWriter, r *http.Request) {
		analyticsProxy.ServeHTTP(w, r)
	})

	// Endpoint de santé de la passerelle
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","service":"gateway-scolaire"}`))
	})

	// Service de l'interface d'administration statique (fallback SPA vers /)
	fs := http.FileServer(http.Dir(staticDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !strings.Contains(r.URL.Path, ".") {
			r.URL.Path = "/"
		}
		fs.ServeHTTP(w, r)
	})

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           withCORS(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("[Scolaire Gateway] Démarrée sur le port %s", port)
	log.Printf("[Scolaire Gateway] student -> %s | grade -> %s", studentServiceTarget, gradeServiceTarget)
	log.Printf("[Scolaire Gateway] teacher -> %s | analytics -> %s", teacherServiceTarget, analyticsServiceTarget)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Échec de lancement de la passerelle scolaire : %v", err)
	}
}
