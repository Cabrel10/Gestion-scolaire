// Package usecases — logique métier applicative (orchestration).
// Dépend uniquement des ports (interfaces), jamais des adapters concrets.
package usecases

import (
	"github.com/Cabrel10/GestionScolaire/services/teacher-service/internal/domain"
	"github.com/Cabrel10/GestionScolaire/services/teacher-service/internal/ports"
)

// TeacherService orchestre les cas d'usage liés aux enseignants.
type TeacherService struct {
	teachers     ports.TeacherRepository
	progressions ports.ProgressionRepository
	tardiness    ports.TardinessRepository
}

// NewTeacherService injecte les dépendances (constructeur DI).
func NewTeacherService(
	t ports.TeacherRepository,
	p ports.ProgressionRepository,
	l ports.TardinessRepository,
) *TeacherService {
	return &TeacherService{teachers: t, progressions: p, tardiness: l}
}

// ListTeachers retourne tous les enseignants.
func (s *TeacherService) ListTeachers() ([]domain.Teacher, error) {
	return s.teachers.ListTeachers()
}

// GetTeacher retourne un enseignant par ID.
func (s *TeacherService) GetTeacher(id string) (domain.Teacher, error) {
	return s.teachers.GetTeacher(id)
}

// ListProgressions recalcule le taux avant restitution (règle métier).
func (s *TeacherService) ListProgressions() ([]domain.CourseProgression, error) {
	items, err := s.progressions.ListProgressions()
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].ProgressionRate = items[i].Rate()
	}
	return items, nil
}

// ListTardiness retourne les logs de retard.
func (s *TeacherService) ListTardiness() ([]domain.TardinessLog, error) {
	return s.tardiness.ListTardiness()
}
