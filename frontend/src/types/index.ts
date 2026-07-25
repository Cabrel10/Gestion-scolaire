// =============================================================================
// MAPNET SCOLAIRE — Contrats de données TypeScript (DTOs)
// Source de vérité partagée entre l'UI et le client API typé.
// Modélisation métier ERP : gestion des cas à la marge (absences justifiées,
// dossier médical, statut financier bloquant l'accès aux résultats).
// =============================================================================

// -----------------------------------------------------------------------------
// Élèves
// -----------------------------------------------------------------------------

export type StudentStatus = "ADMIS" | "ECHEC" | "EN_ATTENTE";

/** Aptitude physique / médicale de l'élève. */
export type MedicalStatus =
  | "APTE"
  | "INAPTE_PARTIEL" // ex : dispensé de sport
  | "INAPTE_TOTAL"; // maladie prolongée

/** Statut financier : INSOLVABLE bloque l'accès au relevé de notes. */
export type FinancialStatus = "SOLVABLE" | "EN_DETTE" | "INSOLVABLE";

export interface Student {
  id: string;
  firstName: string;
  lastName: string;
  email: string;
  className: string;
  enrollmentDate: string; // ISO-8601
  status: StudentStatus;
  gpa: number; // /20
  medicalStatus: MedicalStatus;
  financialStatus: FinancialStatus;
}

// -----------------------------------------------------------------------------
// Notes & Présence
// -----------------------------------------------------------------------------

/**
 * Statut de présence lié à une évaluation.
 * - PRESENT : la note compte normalement.
 * - ABSENT_JUSTIFIE : neutralise le coefficient (n'impacte pas la moyenne).
 * - ABSENT_NON_JUSTIFIE : zéro d'office (éliminatoire).
 */
export type AttendanceStatus =
  | "PRESENT"
  | "ABSENT_JUSTIFIE"
  | "ABSENT_NON_JUSTIFIE";

export interface Grade {
  id: string;
  studentId: string;
  subject: string;
  score: number | null; // /20 — null si absence
  coefficient: number;
  attendanceStatus: AttendanceStatus;
  semester: string;
  updatedAt: string; // ISO-8601
}

export interface ReportCard {
  studentId: string;
  average: number;
  status: StudentStatus;
  warnings: string[];
  /** Accès verrouillé si l'élève est INSOLVABLE. */
  locked?: boolean;
}

// -----------------------------------------------------------------------------
// Enseignants & Progression (teacher-service, port 8087)
// -----------------------------------------------------------------------------

export interface Teacher {
  id: string;
  name: string;
  subjects: string[];
  weeklyHours: number;
  totalTardies: number;
}

export interface CourseProgression {
  courseId: string;
  subject: string;
  className: string;
  completedLessons: number;
  totalSyllabus: number;
  progressionRate: number; // %
}

// -----------------------------------------------------------------------------
// IA Analytics (analytics-service, port 8088)
// -----------------------------------------------------------------------------

export interface StudentProfile {
  studentId: string;
  name: string;
  clusterId: number;
  clusterProfile: string;
  pcaCoordinates: [number, number];
  explainedVarianceRatio?: number[];
}

// -----------------------------------------------------------------------------
// Enveloppe API
// -----------------------------------------------------------------------------

/** Enveloppe standard renvoyée par la Gateway (contrat backend hexagonal). */
export interface ApiResponse<T> {
  success: boolean;
  data: T;
  error?: {
    code: string;
    message: string;
  };
}
