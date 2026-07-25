"use client";

import * as React from "react";
import { toast } from "sonner";
import { RefreshCw, UserCog, Clock, AlertTriangle } from "lucide-react";

import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { api, ApiError } from "@/lib/api-client";
import type { Teacher } from "@/types";

function normalize(raw: Record<string, unknown>): Teacher {
  return {
    id: String(raw.teacher_id ?? raw.id ?? ""),
    name: String(raw.name ?? ""),
    subjects: Array.isArray(raw.subjects) ? (raw.subjects as string[]) : [],
    weeklyHours: Number(raw.weekly_hours ?? raw.weeklyHours ?? 0),
    totalTardies: Number(raw.total_tardies ?? raw.totalTardies ?? 0),
  };
}

export default function TeachersPage() {
  const [teachers, setTeachers] = React.useState<Teacher[] | null>(null);
  const [error, setError] = React.useState<string | null>(null);

  const load = React.useCallback(async () => {
    setTeachers(null);
    setError(null);
    try {
      const data = await api.get<Record<string, unknown>[]>("/api/teachers");
      setTeachers((data ?? []).map(normalize));
    } catch (err) {
      const msg = err instanceof ApiError ? err.message : "Erreur inconnue";
      setError(msg);
      toast.error("Chargement des enseignants impossible", { description: msg });
    }
  }, []);

  React.useEffect(() => {
    load();
  }, [load]);

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="Enseignants"
        description="Répartition horaire hebdomadaire et suivi de la ponctualité."
        action={
          <Button variant="outline" size="sm" onClick={load}>
            <RefreshCw className="mr-2 size-4" />
            Actualiser
          </Button>
        }
      />

      <Card>
        <CardContent className="p-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>ID</TableHead>
                <TableHead>Nom</TableHead>
                <TableHead>Matières</TableHead>
                <TableHead className="text-right">
                  <Clock className="ml-auto size-4" />
                </TableHead>
                <TableHead className="text-right">
                  <AlertTriangle className="ml-auto size-4" />
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {teachers === null && !error
                ? Array.from({ length: 3 }).map((_, i) => (
                    <TableRow key={i}>
                      <TableCell>
                        <Skeleton className="h-4 w-20" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="h-4 w-32" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="h-4 w-40" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="ml-auto h-4 w-10" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="ml-auto h-4 w-10" />
                      </TableCell>
                    </TableRow>
                  ))
                : null}

              {teachers?.map((t) => (
                <TableRow key={t.id}>
                  <TableCell className="text-primary font-mono text-sm font-medium">
                    <UserCog className="mr-1 inline size-3.5" />
                    {t.id}
                  </TableCell>
                  <TableCell className="font-medium">{t.name}</TableCell>
                  <TableCell>
                    <div className="flex flex-wrap gap-1">
                      {t.subjects.map((s) => (
                        <Badge key={s} variant="secondary">
                          {s}
                        </Badge>
                      ))}
                    </div>
                  </TableCell>
                  <TableCell className="text-right font-mono">
                    {t.weeklyHours}h
                  </TableCell>
                  <TableCell className="text-right">
                    <Badge
                      variant={t.totalTardies > 0 ? "destructive" : "default"}
                    >
                      {t.totalTardies}
                    </Badge>
                  </TableCell>
                </TableRow>
              ))}

              {(error || (teachers && teachers.length === 0)) && (
                <TableRow>
                  <TableCell
                    colSpan={5}
                    className="text-muted-foreground py-10 text-center"
                  >
                    {error
                      ? `Impossible de charger les données (${error})`
                      : "Aucun enseignant enregistré."}
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
}
