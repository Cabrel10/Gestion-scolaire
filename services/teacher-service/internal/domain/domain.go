// Package domain — entités métier pures (couche cœur hexagonale).
// Aucune dépendance framework/IO ici : uniquement des règles métier.
package domain

import "time"

// Teacher représente un enseignant, ses matières et sa charge hebdomadaire.
type Teacher struct {
	ID           string   `json:"teacher_id"`
	Name         string   `json:"name"`
	Subjects     []string `json:"subjects"`
	WeeklyHours  int      `json:"weekly_hours"`
	TotalTardies int      `json:"total_tardies"`
}

// CourseProgression suit l'avancement du syllabus annuel d'une matière.
type CourseProgression struct {
	CourseID         string  `json:"course_id"`
	Subject          string  `json:"subject"`
	Class            string  `json:"class"`
	CompletedLessons int     `json:"completed_lessons"`
	TotalSyllabus    int     `json:"total_syllabus"`
	ProgressionRate  float64 `json:"progression_rate"` // (Completed / Total) * 100
}

// Rate recalcule le taux de progression (règle métier pure).
func (c CourseProgression) Rate() float64 {
	if c.TotalSyllabus <= 0 {
		return 0
	}
	return (float64(c.CompletedLessons) / float64(c.TotalSyllabus)) * 100.0
}

// TardinessLog trace un retard d'enseignant.
type TardinessLog struct {
	ID         string    `json:"log_id"`
	TeacherID  string    `json:"teacher_id"`
	DelayMin   int       `json:"delay_minutes"`
	RecordedAt time.Time `json:"recorded_at"`
}

// AttendanceStatus — statut de présence lié à une évaluation.
// ABSENT_JUSTIFIE neutralise le coefficient ; ABSENT_NON_JUSTIFIE = zéro.
type AttendanceStatus string

const (
	Present           AttendanceStatus = "PRESENT"
	AbsentJustifie    AttendanceStatus = "ABSENT_JUSTIFIE"
	AbsentNonJustifie AttendanceStatus = "ABSENT_NON_JUSTIFIE"
)

// Attendance — enregistrement d'assiduité d'un élève à une séance.
type Attendance struct {
	ID         string           `json:"attendance_id"`
	StudentID  string           `json:"student_id"`
	CourseID   string           `json:"course_id"`
	Status     AttendanceStatus `json:"status"`
	DelayMin   int              `json:"delay_minutes"`
	RecordedAt time.Time        `json:"recorded_at"`
}

// Curriculum — programme annuel d'une matière pour une classe.
type Curriculum struct {
	ID          string   `json:"curriculum_id"`
	Subject     string   `json:"subject"`
	Class       string   `json:"class"`
	Modules     []string `json:"modules"`
	TotalWeeks  int      `json:"total_weeks"`
	CurrentWeek int      `json:"current_week"`
}

// Extracurricular — activité scolaire hors programme officiel.
type Extracurricular struct {
	ID           string   `json:"activity_id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"` // Sport, Culture, Sciences...
	Supervisor   string   `json:"supervisor"`
	Participants []string `json:"participants"`
}
