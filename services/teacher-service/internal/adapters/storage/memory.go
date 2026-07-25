// Package storage — adapter de persistance (implémentation in-memory des ports).
// Remplaçable par un adapter Postgres sans toucher au domaine ni aux usecases.
package storage

import (
	"fmt"
	"time"

	"github.com/Cabrel10/GestionScolaire/services/teacher-service/internal/domain"
)

// MemoryStore implémente TeacherRepository, ProgressionRepository, TardinessRepository.
type MemoryStore struct {
	teachers     []domain.Teacher
	progressions []domain.CourseProgression
	tardiness    []domain.TardinessLog
}

// NewMemoryStore initialise le store avec un jeu de données de démonstration.
func NewMemoryStore() *MemoryStore {
	now := time.Now().UTC()
	return &MemoryStore{
		teachers: []domain.Teacher{
			{ID: "tch_001", Name: "M. Nkeng Robert", Subjects: []string{"Mathématiques", "Physique"}, WeeklyHours: 18, TotalTardies: 1},
			{ID: "tch_002", Name: "Mme Etoa Solange", Subjects: []string{"Français", "Littérature"}, WeeklyHours: 15, TotalTardies: 0},
			{ID: "tch_003", Name: "M. Fotso Bernard", Subjects: []string{"SVT", "Chimie"}, WeeklyHours: 16, TotalTardies: 3},
		},
		progressions: []domain.CourseProgression{
			{CourseID: "crs_math_3e", Subject: "Mathématiques", Class: "3ème", CompletedLessons: 42, TotalSyllabus: 60},
			{CourseID: "crs_fr_3e", Subject: "Français", Class: "3ème", CompletedLessons: 30, TotalSyllabus: 55},
			{CourseID: "crs_svt_3e", Subject: "SVT", Class: "3ème", CompletedLessons: 18, TotalSyllabus: 48},
			{CourseID: "crs_phys_3e", Subject: "Physique", Class: "3ème", CompletedLessons: 51, TotalSyllabus: 58},
		},
		tardiness: []domain.TardinessLog{
			{ID: "trd_001", TeacherID: "tch_001", DelayMin: 10, RecordedAt: now.Add(-72 * time.Hour)},
			{ID: "trd_002", TeacherID: "tch_003", DelayMin: 25, RecordedAt: now.Add(-48 * time.Hour)},
			{ID: "trd_003", TeacherID: "tch_003", DelayMin: 5, RecordedAt: now.Add(-24 * time.Hour)},
		},
	}
}

// ListTeachers retourne tous les enseignants.
func (m *MemoryStore) ListTeachers() ([]domain.Teacher, error) {
	return m.teachers, nil
}

// GetTeacher retourne un enseignant par ID ou une erreur métier.
func (m *MemoryStore) GetTeacher(id string) (domain.Teacher, error) {
	for _, t := range m.teachers {
		if t.ID == id {
			return t, nil
		}
	}
	return domain.Teacher{}, fmt.Errorf("enseignant %q introuvable", id)
}

// ListProgressions retourne les progressions de cours.
func (m *MemoryStore) ListProgressions() ([]domain.CourseProgression, error) {
	return m.progressions, nil
}

// ListTardiness retourne les logs de retard.
func (m *MemoryStore) ListTardiness() ([]domain.TardinessLog, error) {
	return m.tardiness, nil
}
