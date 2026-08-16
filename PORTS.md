# Gestion-scolaire — Cartographie des ports

Référence unique des ports utilisés par les services du projet, pour éviter
les collisions avec les autres projets du VPS (MAPNET notamment — voir
`MAPNET/PORTS.md`).

## Services du projet

| Port  | Service            | Techno         | Notes                                        |
|-------|--------------------|----------------|----------------------------------------------|
| 8081  | gateway-scolaire   | Go             | Point d'entrée API ; route vers les services |
| 8085  | student-service    | Python         | Gestion élèves                               |
| 8086  | grade-service      | Python (bina)  | Notes / bulletins                            |
| 8087  | teacher-service    | Python         | Enseignants                                  |
| 8089  | analytics-service  | Python FastAPI | **Migré de 8088 → 8089** (commit afc12a7)    |
| 8082  | frontend (Next.js) | Node           | Dev/serveur web UI                           |

## Historique des collisions

- **8088** : anciennement analytics-service — **collision avec le backend DDD
  MAPNET** (8088 aussi). Résolu le 2026-08-16 par migration vers **8089**
  (commit `afc12a7`, gateway `ANALYTICS_SERVICE_URL` par défaut → :8089).

## Ports réservés par d'autres projets (NE PAS UTILISER)

| Port  | Projet  | Service                    |
|-------|---------|----------------------------|
| 8080  | MAPNET  | gateway                    |
| 8088  | MAPNET  | backend DDD                |
| 8093  | MAPNET  | routing                    |
| 8095  | MAPNET  | gps-collect                |
| 8096  | MAPNET  | map-engine                 |
| 8099  | MAPNET  | APK                        |
| 8770  | ADAN0   | dashboard Mission Control  |
| 9092  | MAPNET  | Kafka                      |
| 5432  | MAPNET  | Postgres                   |

## Règle

Toute ajout de service DOIT : 1) vérifier cette table + `ss -tlnp`, 2) mettre
à jour ce fichier dans le même commit que le code.
