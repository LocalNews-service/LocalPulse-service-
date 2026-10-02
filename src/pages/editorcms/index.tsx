import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { Card, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { useAuth } from "@/contexts/AuthContext";
import { fetchEditorOverview } from "@/Api/service/editor.service";
import { ClipboardList, FileText, Users, CheckCircle, Megaphone, Building2 } from "lucide-react";

export default function EditorDashboardPage() {
  const { getToken } = useAuth();

  const { data, isLoading } = useQuery({
    queryKey: ["editor-overview"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorOverview(token);
    },
  });

  const stats = [
    { label: "Oczekujące zgłoszenia", value: data?.pending ?? 0, icon: ClipboardList, href: "/editor/submissions?status=PENDING", color: "text-amber-600", bg: "bg-amber-50" },
    { label: "Zatwierdzone", value: data?.approved ?? 0, icon: CheckCircle, href: "/editor/submissions?status=APPROVED", color: "text-blue-600", bg: "bg-blue-50" },
    { label: "Opublikowane posty", value: data?.posts ?? 0, icon: FileText, href: "/editor/posts", color: "text-emerald-600", bg: "bg-emerald-50" },
    { label: "Użytkownicy", value: data?.users ?? 0, icon: Users, href: "/editor/users", color: "text-violet-600", bg: "bg-violet-50" },
    { label: "Ogłoszenia do moderacji", value: data?.classifiedsPending ?? 0, icon: Megaphone, href: "/editor/classifieds?status=PENDING", color: "text-orange-600", bg: "bg-orange-50" },
    { label: "Firmy do moderacji", value: data?.businessPending ?? 0, icon: Building2, href: "/editor/business?status=PENDING", color: "text-cyan-600", bg: "bg-cyan-50" },
  ];

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-3xl md:text-5xl font-black text-slate-900 tracking-tight">
          Panel redakcji
        </h1>
        <p className="text-slate-500 text-lg mt-2">
          Weryfikuj zgłoszenia, publikuj artykuły i zarządzaj treścią.
        </p>
      </div>

      {isLoading ? (
        <p className="text-muted-foreground">Ładowanie statystyk…</p>
      ) : (
        <div className="grid grid-cols-2 lg:grid-cols-3 gap-4">
          {stats.map((stat) => (
            <Card key={stat.label} className="border-none shadow-sm rounded-2xl">
              <CardContent className="p-6">
                <div className={`inline-flex p-3 rounded-xl ${stat.bg} ${stat.color} mb-4`}>
                  <stat.icon className="h-6 w-6" />
                </div>
                <p className="text-3xl font-black">{stat.value}</p>
                <p className="text-sm text-muted-foreground mt-1">{stat.label}</p>
                <Button asChild variant="link" className="px-0 mt-2">
                  <Link to={stat.href}>Zobacz</Link>
                </Button>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
