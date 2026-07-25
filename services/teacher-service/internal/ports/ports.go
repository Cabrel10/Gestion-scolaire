// Package ports — interfaces (contrats) de la couche hexagonale.
// Les usecases dépendent de ces abstractions, jamais des implémentations.
package ports

import "github.com/Cabrel10/GestionScolaire/services/teacher-service/internal/domain"

// TeacherRepository — port de persistance des enseignants.
type TeacherRepository interface {
	ListTeachers() ([]domain.Teacher, error)
	GetTeacher(id string) (domain.Teacher, error)
}

// ProgressionRepository — port de persistance de la progression des cours.
type ProgressionRepository interface {
	ListProgressions() ([]domain.CourseProgression, error)
}

// TardinessRepository — port de persistance des retards.
type TardinessRepository interface {
	ListTardiness() ([]domain.TardinessLog, error)
}
