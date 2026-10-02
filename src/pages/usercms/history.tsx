import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Card, CardContent } from "@/components/ui/card";
import { StatusBadge } from "@/components/UserDashboard/StatusBadge";
import { useAuth } from "@/contexts/AuthContext";
import { fetchMySubmissions } from "@/Api/service/submissions.service";
import type { SubmissionStatus } from "@/lib/temporary-mock/mock";
import pl from "@/i18n/pl";
import { Calendar, MapPin } from "lucide-react";

export default function HistoryPage() {
  const { getToken } = useAuth();

  const { data: submissions = [], isLoading } = useQuery({
    queryKey: ["my-submissions"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchMySubmissions(token);
    },
  });

  return (
    <div className="space-y-8">
      <div className="space-y-1">
        <h1 className="text-3xl md:text-5xl font-black text-slate-900 tracking-tight">
          {pl.cms.historyTitle}
        </h1>
        <p className="text-slate-500 text-lg">{pl.cms.historySubtitle}</p>
      </div>

      {isLoading ? (
        <p>Ładowanie…</p>
      ) : submissions.length === 0 ? (
        <p className="text-muted-foreground">{pl.mySubmissions.noSubmissionsDesc}</p>
      ) : (
        <div className="space-y-3">
          {submissions.map((s) => (
            <Card key={s.id} className="border-none shadow-sm hover:border-primary/20 transition-colors">
              <CardContent className="p-4 space-y-2">
                <div className="flex justify-between items-start gap-2">
                  <StatusBadge status={s.status as SubmissionStatus} />
                  <span className="text-xs text-muted-foreground flex items-center gap-1">
                    <Calendar className="h-3 w-3" />
                    {s.date} {s.time}
                  </span>
                </div>
                <p className="font-semibold flex items-center gap-1">
                  <MapPin className="h-4 w-4" />
                  {s.locationName}
                </p>
                <p className="text-sm text-muted-foreground line-clamp-2">{s.description}</p>
                <Link
                  to={`/user/history/${s.id}`}
                  className="text-sm font-semibold text-primary hover:underline"
                >
                  Szczegóły zgłoszenia
                </Link>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
