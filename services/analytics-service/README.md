# analytics-service (Python FastAPI, port 8088)

Moteur d'analyse Data Science des élèves : **ACP (PCA) + K-Means + ADL (LDA)**.

## Environnement — Conda (centralisé)

Les environnements virtuels du projet sont centralisés via **Conda**
(`/home/ubuntu/webapp/MORNINGSTAR/miniconda3`).

Environnement dédié : **`scolaire_analytics`** (Python 3.12, cloné de `trading_env`
pour réutiliser `scikit-learn` / `numpy`, + `fastapi` / `uvicorn` via pip).

```bash
# Activer
conda activate scolaire_analytics

# (re)créer si besoin
conda create -y -n scolaire_analytics --clone trading_env
conda activate scolaire_analytics
pip install fastapi "uvicorn[standard]" pydantic
```

## Lancement

```bash
conda activate scolaire_analytics
uvicorn app.main:app --host 0.0.0.0 --port 8088
```

## Endpoints

| Méthode | Route                          | Description                                   |
|---------|--------------------------------|-----------------------------------------------|
| GET     | `/health`                      | Sonde de disponibilité                        |
| POST    | `/api/analytics/classify`      | Classe une cohorte (ACP + K-Means)            |
| POST    | `/api/analytics/failure-risk`  | Prédit le risque d'échec (ADL supervisé)      |

Features par élève : `[math_score, language_score, attendance_rate, tardiness_count]`.
