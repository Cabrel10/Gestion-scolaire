import { Users, GraduationCap, AlertTriangle, TrendingUp } from "lucide-react";

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";

const stats = [
  {
    label: "Total Étudiants",
    value: "—",
    icon: Users,
    hint: "Registre nominatif",
  },
  {
    label: "Taux d'Admission",
    value: "—",
    icon: GraduationCap,
    hint: "Moyenne ≥ 10/20",
  },
  {
    label: "Alertes Évaluation",
    value: "—",
    icon: AlertTriangle,
    hint: "Bulletins en échec",
  },
  {
    label: "Moyenne Générale",
    value: "—",
    icon: TrendingUp,
    hint: "Tous niveaux",
  },
];

export default function DashboardOverviewPage() {
  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Vue d'ensemble</h1>
          <p className="text-muted-foreground text-sm">
            Tableau de bord analytique du portail scolaire.
          </p>
        </div>
        <Badge variant="outline" className="gap-1.5">
          <span className="bg-success size-2 rounded-full" />
          Services en ligne
        </Badge>
      </div>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {stats.map((s) => (
          <Card key={s.label}>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-muted-foreground text-sm font-medium">
                {s.label}
              </CardTitle>
              <s.icon className="text-muted-foreground size-4" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{s.value}</div>
              <p className="text-muted-foreground text-xs">{s.hint}</p>
            </CardContent>
          </Card>
        ))}
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Fondation validée ✅</CardTitle>
        </CardHeader>
        <CardContent className="text-muted-foreground text-sm leading-relaxed">
          <p>
            Design System opérationnel : Next.js 16 (App Router) · TypeScript
            strict · Shadcn/UI (Radix + Tailwind v4) · next-themes (Dark/Light).
          </p>
          <p className="mt-2">
            Sidebar collapsible, Header avec breadcrumbs dynamiques, ThemeToggle
            et UserMenu sont en place. Les pages métier (Étudiants, Notes) sont
            câblées sur le client API typé vers la Gateway Go hexagonale.
          </p>
        </CardContent>
      </Card>
    </div>
  );
}
