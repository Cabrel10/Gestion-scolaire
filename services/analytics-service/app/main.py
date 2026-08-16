"""
analytics-service — API FastAPI (port 8089).

Expose le moteur d'analyse Data Science (ACP + K-Means + ADL) de l'école.
Contrat de réponse enveloppé { success, data, error } aligné sur la Gateway Go.
"""

from __future__ import annotations

from typing import Any

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel, Field

from .clustering import StudentAnalyticsEngine

app = FastAPI(
    title="MapNet Scolaire — Analytics Service",
    description="Moteur d'analyse multidimensionnelle des élèves (ACP + K-Means + ADL).",
    version="1.0.0",
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)

engine = StudentAnalyticsEngine(n_clusters=3, random_state=42)


# --------------------------------------------------------------------------- #
# Schémas d'entrée
# --------------------------------------------------------------------------- #
class StudentFeatures(BaseModel):
    student_id: str = Field(..., description="Identifiant unique de l'élève")
    name: str = ""
    math_score: float = 0.0
    language_score: float = 0.0
    attendance_rate: float = 100.0
    tardiness_count: int = 0


class FailureRiskRequest(BaseModel):
    students: list[StudentFeatures]
    labels: list[int] = Field(..., description="0 = admis, 1 = à risque")


# --------------------------------------------------------------------------- #
# Enveloppe de réponse
# --------------------------------------------------------------------------- #
def ok(data: Any) -> dict[str, Any]:
    return {"success": True, "data": data}


def fail(code: str, message: str) -> dict[str, Any]:
    return {"success": False, "error": {"code": code, "message": message}}


# --------------------------------------------------------------------------- #
# Endpoints
# --------------------------------------------------------------------------- #
@app.get("/health")
def health() -> dict[str, Any]:
    return ok({"status": "healthy", "service": "analytics-service"})


@app.post("/api/analytics/classify")
def classify(students: list[StudentFeatures]) -> dict[str, Any]:
    """
    Classe une cohorte d'élèves via ACP + K-Means.
    Renvoie par élève : cluster_id, cluster_profile, pca_coordinates.
    """
    try:
        payload = [s.model_dump() for s in students]
        result = engine.classify(payload)
        # On aplatit `results` au niveau `data` pour rester compatible
        # avec le client front (qui lit data.results).
        return ok(result)
    except Exception as exc:  # noqa: BLE001 — surface l'erreur proprement
        return fail("ANALYTICS_ERROR", str(exc))


@app.post("/api/analytics/failure-risk")
def failure_risk(req: FailureRiskRequest) -> dict[str, Any]:
    """Prédit le risque d'échec par ADL (apprentissage supervisé)."""
    try:
        payload = [s.model_dump() for s in req.students]
        result = engine.predict_failure_risk(payload, req.labels)
        if "error" in result:
            return fail("LDA_ERROR", result["error"])
        return ok(result)
    except Exception as exc:  # noqa: BLE001
        return fail("ANALYTICS_ERROR", str(exc))
