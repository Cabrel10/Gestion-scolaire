"use client";

import * as React from "react";
import { toast } from "sonner";
import { BrainCircuit, Play, Sparkles } from "lucide-react";

import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  CardDescription,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { api, ApiError } from "@/lib/api-client";
import type { StudentProfile } from "@/types";

// Échantillon envoyé au moteur ACP/K-Means (features multidimensionnelles).
const SAMPLE = [
  { student_id: "std_001", name: "Amadou Bello", math_score: 16, language_score: 11, attendance_rate: 95, tardiness_count: 1 },
  { student_id: "std_002", name: "Fabiola Moumbe", math_score: 12, language_score: 17, attendance_rate: 98, tardiness_count: 0 },
  { student_id: "std_003", name: "Victorien Essengue", math_score: 8, language_score: 9, attendance_rate: 70, tardiness_count: 6 },
  { student_id: "std_004", name: "Ines Ntoutoume", math_score: 18, language_score: 14, attendance_rate: 99, tardiness_count: 0 },
  { student_id: "std_005", name: "Karl Mbarga", math_score: 6, language_score: 15, attendance_rate: 85, tardiness_count: 3 },
  { student_id: "std_006", name: "Sandra Owona", math_score: 9, language_score: 8, attendance_rate: 60, tardiness_count: 8 },
];

const CLUSTER_COLORS = [
  "oklch(0.62 0.19 42)", // orange
  "oklch(0.65 0.18 155)", // vert
  "oklch(0.60 0.20 265)", // bleu-violet
  "oklch(0.65 0.20 20)", // rouge
];

function normalize(raw: Record<string, unknown>): StudentProfile {
  const coords = raw.pca_coordinates ?? raw.pcaCoordinates ?? [0, 0];
  const c = Array.isArray(coords) ? coords : [0, 0];
  return {
    studentId: String(raw.student_id ?? raw.studentId ?? ""),
    name: String(raw.name ?? ""),
    clusterId: Number(raw.cluster_id ?? raw.clusterId ?? 0),
    clusterProfile: String(raw.cluster_profile ?? raw.clusterProfile ?? "—"),
    pcaCoordinates: [Number(c[0] ?? 0), Number(c[1] ?? 0)],
    explainedVarianceRatio: (raw.explained_variance_ratio ??
      raw.explainedVarianceRatio) as number[] | undefined,
  };
}

// Projette les coordonnées ACP dans un viewBox 100x100.
function scatterPoints(profiles: StudentProfile[]) {
  const xs = profiles.map((p) => p.pcaCoordinates[0]);
  const ys = profiles.map((p) => p.pcaCoordinates[1]);
  const minX = Math.min(...xs, -1);
  const maxX = Math.max(...xs, 1);
  const minY = Math.min(...ys, -1);
  const maxY = Math.max(...ys, 1);
  const pad = 10;
  const scale = (v: number, lo: number, hi: number) =>
    pad + ((v - lo) / (hi - lo || 1)) * (100 - 2 * pad);
  return profiles.map((p) => ({
    ...p,
    cx: scale(p.pcaCoordinates[0], minX, maxX),
    cy: 100 - scale(p.pcaCoordinates[1], minY, maxY),
  }));
}

export default function AnalyticsPage() {
  const [profiles, setProfiles] = React.useState<StudentProfile[] | null>(null);
  const [loading, setLoading] = React.useState(false);
  const [error, setError] = React.useState<string | null>(null);

  const classify = React.useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.post<{ results?: Record<string, unknown>[] }>(
        "/api/analytics/classify",
        SAMPLE,
      );
      const raw = res?.results ?? [];
      setProfiles(raw.map(normalize));
      toast.success("Classification ACP / K-Means terminée");
    } catch (err) {
      const msg = err instanceof ApiError ? err.message : "Erreur inconnue";
      setError(msg);
      toast.error("Le moteur d'analyse est injoignable", { description: msg });
    } finally {
      setLoading(false);
    }
  }, []);

  const points = profiles ? scatterPoints(profiles) : [];
  const variance = profiles?.[0]?.explainedVarianceRatio;

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="IA Analytics"
        description="Profilage multidimensionnel des élèves — ACP + K-Means (apprentissage non supervisé)."
        action={
          <Button size="sm" onClick={classify} disabled={loading}>
            {loading ? (
              <Sparkles className="mr-2 size-4 animate-pulse" />
            ) : (
              <Play className="mr-2 size-4" />
            )}
            Lancer la classification
          </Button>
        }
      />

      <div className="grid gap-4 lg:grid-cols-2">
        {/* Scatter ACP */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <BrainCircuit className="text-primary size-4" />
              Projection ACP (2 composantes)
            </CardTitle>
            <CardDescription>
              {variance
                ? `Variance expliquée : ${(variance[0] * 100).toFixed(1)}% + ${(
                    variance[1] * 100
                  ).toFixed(1)}%`
                : "Chaque point = un élève, coloré par cluster."}
            </CardDescription>
          </CardHeader>
          <CardContent>
            {loading ? (
              <Skeleton className="aspect-square w-full" />
            ) : profiles ? (
              <svg
                viewBox="0 0 100 100"
                className="bg-muted/30 aspect-square w-full rounded-lg"
              >
                <line x1="50" y1="5" x2="50" y2="95" stroke="currentColor" strokeOpacity="0.1" />
                <line x1="5" y1="50" x2="95" y2="50" stroke="currentColor" strokeOpacity="0.1" />
                {points.map((p) => (
                  <g key={p.studentId}>
                    <circle
                      cx={p.cx}
                      cy={p.cy}
                      r="3"
                      fill={CLUSTER_COLORS[p.clusterId % CLUSTER_COLORS.length]}
                    >
                      <title>{`${p.name} — ${p.clusterProfile}`}</title>
                    </circle>
                    <text
                      x={p.cx}
                      y={p.cy - 4}
                      fontSize="3"
                      textAnchor="middle"
                      fill="currentColor"
                      fillOpacity="0.6"
                    >
                      {p.name.split(" ")[0]}
                    </text>
                  </g>
                ))}
              </svg>
            ) : (
              <div className="text-muted-foreground flex aspect-square w-full items-center justify-center rounded-lg border border-dashed text-sm">
                Lancez la classification pour visualiser les clusters.
              </div>
            )}
          </CardContent>
        </Card>

        {/* Profils K-Means */}
        <Card>
          <CardHeader>
            <CardTitle>Profils identifiés (K-Means)</CardTitle>
            <CardDescription>
              Regroupement en 3 clusters au-delà de la simple moyenne.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            {loading &&
              Array.from({ length: 4 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}

            {!loading &&
              profiles?.map((p) => (
                <div
                  key={p.studentId}
                  className="flex items-center justify-between rounded-lg border p-3"
                >
                  <div className="flex items-center gap-2">
                    <span
                      className="size-3 rounded-full"
                      style={{
                        background:
                          CLUSTER_COLORS[p.clusterId % CLUSTER_COLORS.length],
                      }}
                    />
                    <div>
                      <p className="text-sm font-medium">{p.name}</p>
                      <p className="text-muted-foreground text-xs">
                        {p.studentId}
                      </p>
                    </div>
                  </div>
                  <Badge variant="outline">{p.clusterProfile}</Badge>
                </div>
              ))}

            {!loading && !profiles && !error && (
              <p className="text-muted-foreground py-8 text-center text-sm">
                Aucune analyse exécutée.
              </p>
            )}

            {error && (
              <p className="text-destructive py-8 text-center text-sm">
                {error}
              </p>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
