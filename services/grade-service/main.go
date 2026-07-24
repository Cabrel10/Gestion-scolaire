// MAPNET / GESTION SCOLAIRE
// Microservice de suivi académique : saisie des notes et calcul dynamique des bulletins.
// Repository: github.com/princemabs/SchoolManagement

package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
)

type Grade struct {
	StudentID string  `json:"student_id"`
	Subject   string  `json:"subject"`
	Score     float64 `json:"score"`
}

type ReportCard struct {
	StudentID string   `json:"student_id"`
	Average   float64  `json:"average"`
	Status    string   `json:"status"`
	Warnings  []string `json:"warnings"`
}

var (
	grades = []Grade{
		{StudentID: "std_001", Subject: "Algorithmique", Score: 15.5},
		{StudentID: "std_001", Subject: "Systèmes de Réseaux", Score: 11.0},
		{StudentID: "std_002", Subject: "Algorithmique", Score: 18.0},
		{StudentID: "std_002", Subject: "Architecture Matérielle", Score: 16.5},
		{StudentID: "std_003", Subject: "Algorithmique", Score: 8.5},
		{StudentID: "std_003", Subject: "Systèmes de Réseaux", Score: 9.0},
	}
	mu sync.RWMutex
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8086"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/grades", func(w http.ResponseWriter, r *http.Request) {
		studentID := r.URL.Query().Get("student_id")
		if studentID == "" {
			http.Error(w, "Paramètre student_id manquant", http.StatusBadRequest)
			return
		}

		mu.RLock()
		defer mu.RUnlock()

		var sum float64
		var count float64
		for _, g := range grades {
			if g.StudentID == studentID {
				sum += g.Score
				count++
			}
		}

		average := 0.0
		status := "Non évalué"
		warnings := []string{}

		if count > 0 {
			average = sum / count
			if average < 10.0 {
				status = "Échec"
				warnings = append(warnings, "Moyenne inférieure au seuil de réussite de l'établissement")
			} else {
				status = "Admis"
			}
		}

		card := ReportCard{
			StudentID: studentID,
			Average:   average,
			Status:    status,
			Warnings:  warnings,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(card)
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","service":"grade-service"}`))
	})

	log.Printf("[Grade Service] Opérationnel sur le port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
