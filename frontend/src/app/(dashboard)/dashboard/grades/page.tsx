"use client";

import * as React from "react";
import { toast } from "sonner";
import { RefreshCw, Lock, FileText } from "lucide-react";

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
import type { ReportCard, StudentStatus } from "@/types";

const STATUS_VARIANT: Record<
  StudentStatus,
  "default" | "secondary" | "destructive" | "outline"
> = {
  ADMIS: "default",
  ECHEC: "destructive",
  EN_ATTENTE: "secondary",
};

function normalize(raw: Record<string, unknown>): ReportCard {
  return {
    studentId: String(raw.student_id ?? raw.studentId ?? ""),
    average: Number(raw.average ?? 0),
    status: (raw.status as StudentStatus) ?? "EN_ATTENTE",
    warnings: Array.isArray(raw.warnings) ? (raw.warnings as string[]) : [],
    locked: Boolean(raw.locked ?? false),
  };
}

export default function GradesPage() {
  const [cards, setCards] = React.useState<ReportCard[] | null>(null);
  const [error, setError] = React.useState<string | null>(null);

  const load = React.useCallback(async () => {
    setCards(null);
    setError(null);
    try {
      // Gateway agrège les bulletins depuis grade-service (port 8086).
      const data = await api.get<Record<string, unknown>[]>("/api/grades");
      setCards((data ?? []).map(normalize));
    } catch (err) {
      const msg = err instanceof ApiError ? err.message : "Erreur inconnue";
      setError(msg);
      toast.error("Chargement des bulletins impossible", { description: msg });
    }
  }, []);

  React.useEffect(() => {
    load();
  }, [load]);

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="Notes & Bulletins"
        description="Relevés de notes agrégés. Accès verrouillé si l'élève est insolvable."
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
                <TableHead>Élève</TableHead>
                <TableHead className="text-right">Moyenne</TableHead>
                <TableHead>Décision</TableHead>
                <TableHead>Observations</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {cards === null && !error
                ? Array.from({ length: 3 }).map((_, i) => (
                    <TableRow key={i}>
                      <TableCell>
                        <Skeleton className="h-4 w-24" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="ml-auto h-4 w-12" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="h-5 w-16 rounded-full" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="h-4 w-40" />
                      </TableCell>
                    </TableRow>
                  ))
                : null}

              {cards?.map((c) => (
                <TableRow key={c.studentId}>
                  <TableCell className="text-primary font-mono text-sm font-medium">
                    <FileText className="mr-1 inline size-3.5" />
                    {c.studentId}
                  </TableCell>
                  <TableCell className="text-right font-mono font-medium">
                    {c.locked ? (
                      <span className="text-muted-foreground inline-flex items-center gap-1">
                        <Lock className="size-3.5" /> ——
                      </span>
                    ) : (
                      `${c.average.toFixed(2)}/20`
                    )}
                  </TableCell>
                  <TableCell>
                    <Badge variant={STATUS_VARIANT[c.status]}>{c.status}</Badge>
                  </TableCell>
                  <TableCell className="text-muted-foreground text-sm">
                    {c.warnings.length > 0 ? c.warnings.join(", ") : "—"}
                  </TableCell>
                </TableRow>
              ))}

              {(error || (cards && cards.length === 0)) && (
                <TableRow>
                  <TableCell
                    colSpan={4}
                    className="text-muted-foreground py-10 text-center"
                  >
                    {error
                      ? `Impossible de charger les données (${error})`
                      : "Aucun bulletin disponible."}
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
