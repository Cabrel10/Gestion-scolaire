"use client";

import * as React from "react";
import { toast } from "sonner";
import { RefreshCw, TrendingUp } from "lucide-react";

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
import { Progress } from "@/components/ui/progress";
import { Skeleton } from "@/components/ui/skeleton";
import { api, ApiError } from "@/lib/api-client";
import type { CourseProgression } from "@/types";

function normalize(raw: Record<string, unknown>): CourseProgression {
  const completed = Number(raw.completed_lessons ?? raw.completedLessons ?? 0);
  const total = Number(raw.total_syllabus ?? raw.totalSyllabus ?? 1);
  const rate = Number(
    raw.progression_rate ??
      raw.progressionRate ??
      (total > 0 ? (completed / total) * 100 : 0),
  );
  return {
    courseId: String(raw.course_id ?? raw.courseId ?? ""),
    subject: String(raw.subject ?? ""),
    className: String(raw.class ?? raw.className ?? "—"),
    completedLessons: completed,
    totalSyllabus: total,
    progressionRate: rate,
  };
}

function rateColor(rate: number): string {
  if (rate >= 70) return "text-emerald-500";
  if (rate >= 40) return "text-amber-500";
  return "text-red-500";
}

export default function ProgressionPage() {
  const [courses, setCourses] = React.useState<CourseProgression[] | null>(
    null,
  );
  const [error, setError] = React.useState<string | null>(null);

  const load = React.useCallback(async () => {
    setCourses(null);
    setError(null);
    try {
      const data = await api.get<Record<string, unknown>[]>(
        "/api/teachers/progression",
      );
      setCourses((data ?? []).map(normalize));
    } catch (err) {
      const msg = err instanceof ApiError ? err.message : "Erreur inconnue";
      setError(msg);
      toast.error("Chargement de la progression impossible", {
        description: msg,
      });
    }
  }, []);

  React.useEffect(() => {
    load();
  }, [load]);

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="Progression"
        description="Avancement du programme annuel (syllabus national) par matière."
        action={
          <Button variant="outline" size="sm" onClick={load}>
            <RefreshCw className="mr-2 size-4" />
            Actualiser
          </Button>
        }
      />

      <div className="grid gap-4 md:grid-cols-2">
        {courses === null && !error
          ? Array.from({ length: 4 }).map((_, i) => (
              <Card key={i}>
                <CardHeader>
                  <Skeleton className="h-5 w-40" />
                  <Skeleton className="h-4 w-24" />
                </CardHeader>
                <CardContent className="space-y-3">
                  <Skeleton className="h-2 w-full" />
                  <Skeleton className="h-4 w-32" />
                </CardContent>
              </Card>
            ))
          : null}

        {courses?.map((c) => (
          <Card key={c.courseId}>
            <CardHeader>
              <div className="flex items-start justify-between">
                <div>
                  <CardTitle className="flex items-center gap-2">
                    <TrendingUp className="text-muted-foreground size-4" />
                    {c.subject}
                  </CardTitle>
                  <CardDescription>{c.className}</CardDescription>
                </div>
                <Badge variant="outline" className={rateColor(c.progressionRate)}>
                  {c.progressionRate.toFixed(0)}%
                </Badge>
              </div>
            </CardHeader>
            <CardContent className="space-y-3">
              <Progress value={c.progressionRate} />
              <p className="text-muted-foreground text-sm">
                {c.completedLessons} / {c.totalSyllabus} leçons dispensées
              </p>
            </CardContent>
          </Card>
        ))}
      </div>

      {(error || (courses && courses.length === 0)) && (
        <Card>
          <CardContent className="text-muted-foreground py-10 text-center">
            {error
              ? `Impossible de charger les données (${error})`
              : "Aucune progression enregistrée."}
          </CardContent>
        </Card>
      )}
    </div>
  );
}
