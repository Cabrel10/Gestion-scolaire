// MAPNET / GESTION SCOLAIRE
// Microservice de suivi académique : saisie des notes et calcul dynamique des bulletins.
// Règles métier enrichies :
//   - Score peut être null (absence) ;
//   - ABSENT_JUSTIFIE neutralise le coefficient (n'impacte pas la moyenne) ;
//   - ABSENT_NON_JUSTIFIE = zéro pondéré (éliminatoire) ;
//   - un élève INSOLVABLE voit son bulletin verrouillé (locked=true).
// Repository: github.com/princemabs/SchoolManagement

package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
)

// Statuts de présence.
const (
	Present           = "PRESENT"
	AbsentJustifie    = "ABSENT_JUSTIFIE"
	AbsentNonJustifie = "ABSENT_NON_JUSTIFIE"
)

// Grade — note d'une évaluation. Score nullable (pointeur) pour gérer l'absence.
type Grade struct {
	StudentID        string   `json:"student_id"`
	Subject          string   `json:"subject"`
	Score            *float64 `json:"score"` // null si absence
	Coefficient      float64  `json:"coefficient"`
	AttendanceStatus string   `json:"attendance_status"`
}

// ReportCard — bulletin calculé.
type ReportCard struct {
	StudentID string   `json:"student_id"`
	Average   float64  `json:"average"`
	Status    string   `json:"status"`
	Warnings  []string `json:"warnings"`
	Locked    bool     `json:"locked"`
}

func f(v float64) *float64 { return &v }

var (
	grades = []Grade{
		{StudentID: "std_001", Subject: "Algorithmique", Score: f(15.5), Coefficient: 4, AttendanceStatus: Present},
		{StudentID: "std_001", Subject: "Systèmes de Réseaux", Score: f(11.0), Coefficient: 3, AttendanceStatus: Present},
		{StudentID: "std_002", Subject: "Algorithmique", Score: f(18.0), Coefficient: 4, AttendanceStatus: Present},
		{StudentID: "std_002", Subject: "Architecture Matérielle", Score: f(16.5), Coefficient: 3, AttendanceStatus: Present},
		{StudentID: "std_003", Subject: "Algorithmique", Score: f(8.5), Coefficient: 4, AttendanceStatus: Present},
		{StudentID: "std_003", Subject: "Systèmes de Réseaux", Score: nil, Coefficient: 3, AttendanceStatus: AbsentNonJustifie},
		{StudentID: "std_003", Subject: "Anglais", Score: nil, Coefficient: 2, AttendanceStatus: AbsentJustifie},
	}

	// Statut financier (source : student-service). std_003 EN_DETTE mais pas bloqué.
	// Démonstration : un élève INSOLVABLE aurait locked=true.
	financialStatus = map[string]string{
		"std_001": "SOLVABLE",
		"std_002": "SOLVABLE",
		"std_003": "EN_DETTE",
	}

	mu sync.RWMutex
)

// computeReport applique les règles métier de présence à la moyenne pondérée.
func computeReport(studentID string) ReportCard {
	var weightedSum, weightTotal float64
	warnings := []string{}

	for _, g := range grades {
		if g.StudentID != studentID {
			continue
		}
		switch g.AttendanceStatus {
		case AbsentJustifie:
			// Neutralise le coefficient : la matière n'entre pas dans le calcul.
			warnings = append(warnings, "Absence justifiée en "+g.Subject+" (coefficient neutralisé)")
			continue
		case AbsentNonJustifie:
			// Zéro pondéré.
			weightedSum += 0 * g.Coefficient
			weightTotal += g.Coefficient
			warnings = append(warnings, "Absence non justifiée en "+g.Subject+" (0/20)")
		default: // PRESENT
			if g.Score != nil {
				weightedSum += *g.Score * g.Coefficient
				weightTotal += g.Coefficient
			}
		}
	}

	average := 0.0
	status := "Non évalué"
	if weightTotal > 0 {
		average = weightedSum / weightTotal
		if average < 10.0 {
			status = "Échec"
			warnings = append(warnings, "Moyenne inférieure au seuil de réussite de l'établissement")
		} else {
			status = "Admis"
		}
	}

	locked := financialStatus[studentID] == "INSOLVABLE"
	if locked {
		warnings = append(warnings, "Accès aux résultats bloqué : élève insolvable")
	}

	return ReportCard{
		StudentID: studentID,
		Average:   average,
		Status:    status,
		Warnings:  warnings,
		Locked:    locked,
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8086"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/grades", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		defer mu.RUnlock()

		w.Header().Set("Content-Type", "application/json")

		studentID := r.URL.Query().Get("student_id")
		if studentID != "" {
			// Bulletin d'un élève précis.
			json.NewEncoder(w).Encode(computeReport(studentID))
			return
		}

		// Liste de tous les bulletins (dédupliqué par élève).
		seen := map[string]bool{}
		cards := []ReportCard{}
		for _, g := range grades {
			if !seen[g.StudentID] {
				seen[g.StudentID] = true
				cards = append(cards, computeReport(g.StudentID))
			}
		}
		json.NewEncoder(w).Encode(cards)
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","service":"grade-service"}`))
	})

	log.Printf("[Grade Service] Opérationnel sur le port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
