// MAPNET / GESTION SCOLAIRE
// Microservice de gestion des élèves (enregistrement, historique, édition).
// Repository: github.com/princemabs/SchoolManagement

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Student — entité enrichie avec les cas métier à la marge.
// MedicalStatus : APTE | INAPTE_PARTIEL | INAPTE_TOTAL.
// FinancialStatus : SOLVABLE | EN_DETTE | INSOLVABLE (INSOLVABLE bloque les résultats).
type Student struct {
	ID              string    `json:"student_id"`
	Name            string    `json:"name"`
	Class           string    `json:"class"`
	Status          string    `json:"status"`
	MedicalStatus   string    `json:"medical_status"`
	FinancialStatus string    `json:"financial_status"`
	CreatedAt       time.Time `json:"created_at"`
}

var (
	students = map[string]Student{
		"std_001": {ID: "std_001", Name: "Amadou Bello", Class: "Classe Terminale C", Status: "Actif", MedicalStatus: "APTE", FinancialStatus: "SOLVABLE", CreatedAt: time.Now()},
		"std_002": {ID: "std_002", Name: "Fabiola Moumbe", Class: "Classe Terminale TI", Status: "Actif", MedicalStatus: "APTE", FinancialStatus: "SOLVABLE", CreatedAt: time.Now()},
		"std_003": {ID: "std_003", Name: "Victorien Essengue", Class: "Classe Première TI", Status: "Actif", MedicalStatus: "INAPTE_PARTIEL", FinancialStatus: "EN_DETTE", CreatedAt: time.Now()},
	}
	mu sync.RWMutex
)

// nextStudentIDLocked génère le prochain ID séquentiel std_NNN.
// DOIT être appelé avec mu (write) déjà acquis.
func nextStudentIDLocked() string {
	maxN := 0
	for id := range students {
		var n int
		if _, err := fmt.Sscanf(id, "std_%d", &n); err == nil && n > maxN {
			maxN = n
		}
	}
	return fmt.Sprintf("std_%03d", maxN+1)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/students", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		defer mu.RUnlock()

		list := make([]Student, 0, len(students))
		for _, s := range students {
			list = append(list, s)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	})

	mux.HandleFunc("POST /api/students", func(w http.ResponseWriter, r *http.Request) {
		var s Student
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			http.Error(w, "Requête invalide", http.StatusBadRequest)
			return
		}

		mu.Lock()
		s.CreatedAt = time.Now()
		if s.MedicalStatus == "" {
			s.MedicalStatus = "APTE"
		}
		if s.FinancialStatus == "" {
			s.FinancialStatus = "SOLVABLE"
		}
		// BUG FIX : l'ID n'était jamais généré -> tous les nouveaux élèves
		// s'écrasaient mutuellement sous la clé vide students[""].
		if strings.TrimSpace(s.ID) == "" {
			s.ID = nextStudentIDLocked()
		}
		students[s.ID] = s
		mu.Unlock()

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(s)
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","service":"student-service"}`))
	})

	log.Printf("[Student Service] Opérationnel sur le port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
