"use client";

import * as React from "react";
import { toast } from "sonner";
import { UserPlus, RefreshCw } from "lucide-react";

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
import type {
  Student,
  StudentStatus,
  MedicalStatus,
  FinancialStatus,
} from "@/types";

const STATUS_VARIANT: Record<
  StudentStatus,
  "default" | "secondary" | "destructive" | "outline"
> = {
  ADMIS: "default",
  ECHEC: "destructive",
  EN_ATTENTE: "secondary",
};

// Normalise la réponse backend (raw {student_id,name,class} ou DTO complet).
function normalize(raw: Record<string, unknown>): Student {
  const name = String(raw.name ?? "");
  const [firstName, ...rest] = name.split(" ");
  return {
    id: String(raw.student_id ?? raw.id ?? ""),
    firstName: String(raw.firstName ?? firstName ?? ""),
    lastName: String(raw.lastName ?? rest.join(" ")),
    email: String(raw.email ?? `${(raw.student_id ?? "").toString()}@scolaire.mapnet`),
    className: String(raw.className ?? raw.class ?? "—"),
    enrollmentDate: String(raw.enrollmentDate ?? raw.created_at ?? ""),
    status: (raw.status as StudentStatus) ?? "EN_ATTENTE",
    gpa: Number(raw.gpa ?? 0),
    medicalStatus:
      (raw.medical_status as MedicalStatus) ??
      (raw.medicalStatus as MedicalStatus) ??
      "APTE",
    financialStatus:
      (raw.financial_status as FinancialStatus) ??
      (raw.financialStatus as FinancialStatus) ??
      "SOLVABLE",
  };
}

export default function StudentsPage() {
  const [students, setStudents] = React.useState<Student[] | null>(null);
  const [error, setError] = React.useState<string | null>(null);

  const load = React.useCallback(async () => {
    setStudents(null);
    setError(null);
    try {
      const data = await api.get<Record<string, unknown>[]>("/api/students");
      setStudents((data ?? []).map(normalize));
    } catch (err) {
      const msg =
        err instanceof ApiError ? err.message : "Erreur inconnue";
      setError(msg);
      toast.error("Chargement des élèves impossible", { description: msg });
    }
  }, []);

  React.useEffect(() => {
    load();
  }, [load]);

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="Élèves"
        description="Registre nominatif des élèves inscrits."
        action={
          <>
            <Button variant="outline" size="sm" onClick={load}>
              <RefreshCw className="mr-2 size-4" />
              Actualiser
            </Button>
            <Button size="sm" onClick={() => toast.info("Formulaire à venir")}>
              <UserPlus className="mr-2 size-4" />
              Nouvel élève
            </Button>
          </>
        }
      />

      <Card>
        <CardContent className="p-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>ID</TableHead>
                <TableHead>Nom complet</TableHead>
                <TableHead>Classe</TableHead>
                <TableHead>Statut</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {students === null && !error
                ? Array.from({ length: 4 }).map((_, i) => (
                    <TableRow key={i}>
                      <TableCell>
                        <Skeleton className="h-4 w-20" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="h-4 w-40" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="h-4 w-28" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="h-5 w-16 rounded-full" />
                      </TableCell>
                    </TableRow>
                  ))
                : null}

              {students?.map((s) => (
                <TableRow key={s.id}>
                  <TableCell className="text-primary font-mono text-sm font-medium">
                    {s.id}
                  </TableCell>
                  <TableCell className="font-medium">
                    {s.firstName} {s.lastName}
                  </TableCell>
                  <TableCell className="text-muted-foreground">
                    {s.className}
                  </TableCell>
                  <TableCell>
                    <Badge variant={STATUS_VARIANT[s.status]}>{s.status}</Badge>
                  </TableCell>
                </TableRow>
              ))}

              {(error || (students && students.length === 0)) && (
                <TableRow>
                  <TableCell
                    colSpan={4}
                    className="text-muted-foreground py-10 text-center"
                  >
                    {error
                      ? `Impossible de charger les données (${error})`
                      : "Aucun élève enregistré."}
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
