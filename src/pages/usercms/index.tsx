import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Card, CardContent } from "@/components/ui/card";
import { StatusBadge } from "@/components/UserDashboard/StatusBadge";
import { Button } from "@/components/ui/button";
import { useAuth } from "@/contexts/AuthContext";
import { fetchMySubmissions } from "@/Api/service/submissions.service";
import { fetchNotifications } from "@/Api/service/notifications.service";
import type { SubmissionStatus } from "@/lib/temporary-mock/mock";
import pl from "@/i18n/pl";
import { Plus, Info, CheckCircle, Clock, AlertCircle, Bell } from "lucide-react";

export default function DashboardPage() {
  const { getToken } = useAuth();

  const { data: submissions = [], isLoading } = useQuery({
    queryKey: ["my-submissions"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchMySubmissions(token);
    },
  });

  const { data: notifications } = useQuery({
    queryKey: ["notifications", "dashboard"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchNotifications(token, { limit: 5 });
    },
    staleTime: 20_000,
  });

  const stats = {
    total: submissions.length,
    published: submissions.filter((s) => s.statusCode === "PUBLISHED").length,
    pending: submissions.filter(
      (s) => s.statusCode === "PENDING" || s.statusCode === "APPROVED"
    ).length,
    rejected: submissions.filter((s) => s.statusCode === "REJECTED").length,
  };

  return (
    <div className="space-y-8">
      <div className="flex flex-col gap-6 md:flex-row md:items-end md:justify-between">
        <div className="space-y-1">
          <h1 className="text-3xl md:text-5xl font-black text-slate-900 tracking-tight">
            {pl.cms.dashboardTitle}
          </h1>
          <p className="text-slate-500 text-base md:text-lg font-medium max-w-2xl">
            {pl.cms.dashboardSubtitle}
          </p>
        </div>
        <Button asChild size="lg" className="rounded-2xl w-full md:w-auto">
          <Link to="/user/new">
            {pl.cms.newSubmission} <Plus className="h-5 w-5 ml-2" />
          </Link>
        </Button>
      </div>

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        {[
          { label: pl.cms.stats.all, value: stats.total, icon: Info, color: "text-blue-600", bg: "bg-blue-50" },
          { label: pl.cms.stats.published, value: stats.published, icon: CheckCircle, color: "text-emerald-600", bg: "bg-emerald-50" },
          { label: pl.cms.stats.inProgress, value: stats.pending, icon: Clock, color: "text-amber-600", bg: "bg-amber-50" },
          { label: pl.cms.stats.rejected, value: stats.rejected, icon: AlertCircle, color: "text-rose-600", bg: "bg-rose-50" },
        ].map((stat) => (
          <Card key={stat.label} className="border-none shadow-sm rounded-2xl">
            <CardContent className="p-5 flex items-center gap-4">
              <div className={`p-3 rounded-xl ${stat.bg}`}>
                <stat.icon className={`h-5 w-5 ${stat.color}`} />
              </div>
              <div>
                <p className="text-2xl font-black">{stat.value}</p>
                <p className="text-xs text-muted-foreground">{stat.label}</p>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      <Card className="border-none shadow-sm rounded-2xl">
        <CardContent className="p-5">
          <div className="flex items-center justify-between gap-3">
            <div className="flex items-center gap-3">
              <div className="rounded-xl bg-primary/10 p-3 text-primary">
                <Bell className="h-5 w-5" />
              </div>
              <div>
                <h2 className="font-black">Przepływ informacji z redakcją</h2>
                <p className="text-sm text-muted-foreground">
                  Decyzje, publikacje i uwagi redaktora trafiają tu automatycznie.
                </p>
              </div>
            </div>
            {(notifications?.unreadCount ?? 0) > 0 && (
              <span className="rounded-full bg-primary px-2.5 py-1 text-xs font-bold text-primary-foreground">
                {notifications?.unreadCount} nowych
              </span>
            )}
          </div>

          <div className="mt-4 space-y-2">
            {notifications?.items?.length ? (
              notifications.items.map((item) => (
                <div
                  key={item.id}
                  className="rounded-xl border bg-background p-3 text-sm"
                >
                  <div className="flex items-start justify-between gap-3">
                    <div>
                      <p className="font-semibold">{item.title}</p>
                      <p className="text-muted-foreground">{item.message}</p>
                    </div>
                    {!item.isRead && <span className="mt-1 h-2 w-2 rounded-full bg-primary" />}
                  </div>
                  {item.link && (
                    <Button asChild variant="link" className="h-auto px-0 pt-2 text-xs">
                      <Link to={item.link}>Przejdź do szczegółów</Link>
                    </Button>
                  )}
                </div>
              ))
            ) : (
              <p className="rounded-xl border border-dashed p-4 text-sm text-muted-foreground">
                Brak nowych komunikatów. Po wysłaniu zgłoszenia redakcja otrzyma alert, a Ty zobaczysz tu kolejne statusy.
              </p>
            )}
          </div>
        </CardContent>
      </Card>

      {isLoading ? (
        <p className="text-muted-foreground">Ładowanie zgłoszeń…</p>
      ) : submissions.length === 0 ? (
        <p className="text-muted-foreground">{pl.mySubmissions.noSubmissionsDesc}</p>
      ) : (
        <div className="space-y-3">
          {submissions.map((submission) => (
            <Card key={submission.id} className="border-none shadow-sm">
              <CardContent className="p-4 flex justify-between items-center gap-4">
                <div>
                  <StatusBadge status={submission.status as SubmissionStatus} />
                  <p className="font-semibold mt-2">{submission.locationName}</p>
                  <p className="text-sm text-muted-foreground line-clamp-1">
                    {submission.description}
                  </p>
                </div>
                {submission.articleLink && (
                  <Button size="sm" variant="outline" asChild>
                    <Link to={submission.articleLink}>Artykuł</Link>
                  </Button>
                )}
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
