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

func main() {
	port := env("PORT", "8081")
	studentServiceTarget := env("STUDENT_SERVICE_URL", "http://localhost:8085")
	gradeServiceTarget := env("GRADE_SERVICE_URL", "http://localhost:8086")
	staticDir := env("STATIC_DIR", "./static")

	studentURL, err := url.Parse(studentServiceTarget)
	if err != nil {
		log.Fatalf("Échec de parsing de l'URL student-service : %v", err)
	}

	gradeURL, err := url.Parse(gradeServiceTarget)
	if err != nil {
		log.Fatalf("Échec de parsing de l'URL grade-service : %v", err)
	}

	studentProxy := httputil.NewSingleHostReverseProxy(studentURL)
	gradeProxy := httputil.NewSingleHostReverseProxy(gradeURL)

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
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("[Scolaire Gateway] Démarrée sur le port %s", port)
	log.Printf("[Scolaire Gateway] student-service -> %s | grade-service -> %s", studentServiceTarget, gradeServiceTarget)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Échec de lancement de la passerelle scolaire : %v", err)
	}
}
