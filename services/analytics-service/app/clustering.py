"""
StudentAnalyticsEngine — moteur d'analyse multidimensionnelle des élèves.

Pipeline Data Science :
  1. StandardScaler   : normalisation des features (échelles hétérogènes).
  2. PCA (ACP)        : réduction de dimension à 2 composantes (visualisation).
  3. KMeans           : clustering non supervisé en 3 profils pédagogiques.
  4. LDA (ADL)        : prédiction supervisée du risque d'échec (si labels dispo).

Features attendues par élève :
  [math_score, language_score, attendance_rate, tardiness_count]
"""

from __future__ import annotations

from typing import Any

import numpy as np
from sklearn.cluster import KMeans
from sklearn.decomposition import PCA
from sklearn.discriminant_analysis import LinearDiscriminantAnalysis
from sklearn.preprocessing import StandardScaler

FEATURE_KEYS = ["math_score", "language_score", "attendance_rate", "tardiness_count"]

# Étiquettes lisibles attribuées aux clusters selon leur centroïde.
CLUSTER_LABELS = {
    "scientifique": "Profil Scientifique",
    "litteraire": "Profil Littéraire",
    "fragile": "Profil Fragile (à risque)",
}


class StudentAnalyticsEngine:
    """Encapsule le pipeline ACP + K-Means + ADL."""

    def __init__(self, n_clusters: int = 3, random_state: int = 42) -> None:
        self.n_clusters = n_clusters
        self.random_state = random_state
        self.scaler = StandardScaler()
        self.pca = PCA(n_components=2, random_state=random_state)
        self.kmeans = KMeans(
            n_clusters=n_clusters,
            random_state=random_state,
            n_init=10,
        )
        self.lda: LinearDiscriminantAnalysis | None = None

    # ------------------------------------------------------------------ #
    # Utilitaires
    # ------------------------------------------------------------------ #
    @staticmethod
    def _to_matrix(students: list[dict[str, Any]]) -> np.ndarray:
        """Extrait la matrice de features (n_students, 4)."""
        rows = []
        for s in students:
            rows.append([float(s.get(k, 0) or 0) for k in FEATURE_KEYS])
        return np.asarray(rows, dtype=float)

    def _profile_from_centroid(self, centroid_original: np.ndarray) -> str:
        """
        Interprète un centroïde (échelle d'origine) en profil pédagogique.
        centroid_original = [math, langue, assiduité, retards]
        """
        math, lang, attendance, tardies = centroid_original
        # Profil fragile : faible assiduité OU faibles notes globales.
        if attendance < 80 or (math + lang) / 2 < 10:
            return CLUSTER_LABELS["fragile"]
        if math >= lang:
            return CLUSTER_LABELS["scientifique"]
        return CLUSTER_LABELS["litteraire"]

    # ------------------------------------------------------------------ #
    # Pipeline principal
    # ------------------------------------------------------------------ #
    def classify(self, students: list[dict[str, Any]]) -> dict[str, Any]:
        """
        Exécute ACP + K-Means et renvoie, par élève :
          cluster_id, cluster_profile, pca_coordinates.
        """
        if not students:
            return {"results": [], "explained_variance_ratio": [], "n_clusters": 0}

        x = self._to_matrix(students)
        n = x.shape[0]

        # K-Means a besoin d'au moins n_clusters échantillons.
        k = min(self.n_clusters, n)
        self.kmeans = KMeans(n_clusters=k, random_state=self.random_state, n_init=10)

        x_scaled = self.scaler.fit_transform(x)

        # PCA : n_components ne peut dépasser min(n_samples, n_features).
        n_comp = min(2, x_scaled.shape[0], x_scaled.shape[1])
        self.pca = PCA(n_components=n_comp, random_state=self.random_state)
        coords = self.pca.fit_transform(x_scaled)

        labels = self.kmeans.fit_predict(x_scaled)

        # Centroïdes ramenés à l'échelle d'origine pour interprétation.
        centroids_original = self.scaler.inverse_transform(
            self.kmeans.cluster_centers_
        )
        cluster_profiles = {
            cid: self._profile_from_centroid(centroids_original[cid])
            for cid in range(k)
        }

        results = []
        for i, s in enumerate(students):
            cx = float(coords[i][0])
            cy = float(coords[i][1]) if n_comp > 1 else 0.0
            cid = int(labels[i])
            results.append(
                {
                    "student_id": s.get("student_id", f"idx_{i}"),
                    "name": s.get("name", ""),
                    "cluster_id": cid,
                    "cluster_profile": cluster_profiles[cid],
                    "pca_coordinates": [cx, cy],
                }
            )

        variance = (
            self.pca.explained_variance_ratio_.tolist()
            if hasattr(self.pca, "explained_variance_ratio_")
            else []
        )

        return {
            "results": results,
            "explained_variance_ratio": variance,
            "n_clusters": k,
            "cluster_profiles": cluster_profiles,
        }

    # ------------------------------------------------------------------ #
    # ADL — prédiction supervisée du risque d'échec (optionnel)
    # ------------------------------------------------------------------ #
    def predict_failure_risk(
        self,
        students: list[dict[str, Any]],
        labels: list[int],
    ) -> dict[str, Any]:
        """
        Entraîne une ADL (LinearDiscriminantAnalysis) sur des labels connus
        (0 = admis, 1 = à risque) et renvoie la probabilité d'échec par élève.
        """
        x = self._to_matrix(students)
        y = np.asarray(labels, dtype=int)

        if len(set(y.tolist())) < 2:
            return {"error": "Au moins deux classes sont requises pour l'ADL."}

        x_scaled = self.scaler.fit_transform(x)
        self.lda = LinearDiscriminantAnalysis()
        self.lda.fit(x_scaled, y)
        proba = self.lda.predict_proba(x_scaled)

        out = []
        for i, s in enumerate(students):
            risk = float(proba[i][1]) if proba.shape[1] > 1 else 0.0
            out.append(
                {
                    "student_id": s.get("student_id", f"idx_{i}"),
                    "name": s.get("name", ""),
                    "failure_risk": round(risk, 4),
                }
            )
        return {"results": out}
