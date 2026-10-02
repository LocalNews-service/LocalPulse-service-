import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { AlertTriangle, CheckCircle, EyeOff, XCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { useAuth } from "@/contexts/AuthContext";
import { fetchMarketplaceReports, updateMarketplaceReport } from "@/Api/service/marketplaceAdmin.service";
import { toast } from "sonner";

export default function EditorMarketplaceReportsPage() {
  const { getToken } = useAuth();
  const queryClient = useQueryClient();

  const { data: reports = [], isLoading } = useQuery({
    queryKey: ["marketplace-reports"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchMarketplaceReports(token);
    },
  });

  const update = useMutation({
    mutationFn: async ({ id, status, hideAd }: { id: string; status: "RESOLVED" | "DISMISSED"; hideAd?: boolean }) => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return updateMarketplaceReport(token, id, { status, hideAd });
    },
    onSuccess: () => {
      toast.success("Zgłoszenie zaktualizowane");
      queryClient.invalidateQueries({ queryKey: ["marketplace-reports"] });
    },
    onError: (err: Error) => toast.error(err.message),
  });

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-black">Zgłoszenia naruszeń marketplace</h1>
        <p className="text-muted-foreground">Moderuj spam, oszustwa i naruszenia z modułu Biłgorajskie ogłoszenia.</p>
      </div>

      {isLoading ? <p>Ładowanie…</p> : reports.length === 0 ? (
        <p className="rounded-2xl border border-dashed p-8 text-muted-foreground">Brak zgłoszeń.</p>
      ) : (
        <div className="space-y-4">
          {reports.map((report) => (
            <Card key={report.id} className="border-none shadow-sm">
              <CardContent className="flex flex-col gap-4 p-5 md:flex-row md:items-center md:justify-between">
                <div className="min-w-0 space-y-2">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge variant={report.status === "PENDING" ? "destructive" : "secondary"}>{report.status}</Badge>
                    <Badge variant="outline"><AlertTriangle className="mr-1 h-3 w-3" /> {report.reason}</Badge>
                  </div>
                  <p className="font-black">{report.ad?.title ?? "Usunięte ogłoszenie"}</p>
                  <p className="text-sm text-muted-foreground">Zgłaszający: {report.user?.name ?? "Użytkownik"} · {new Date(report.createdAt).toLocaleString("pl-PL")}</p>
                  {report.note && <p className="text-sm text-muted-foreground">Notatka: {report.note}</p>}
                </div>
                <div className="flex flex-wrap gap-2">
                  {report.ad && <Button variant="outline" size="sm" asChild><Link to={`/ads/${report.ad.id}`} target="_blank">Podgląd</Link></Button>}
                  <Button size="sm" className="gap-1" onClick={() => update.mutate({ id: report.id, status: "RESOLVED" })}><CheckCircle className="h-4 w-4" /> Rozwiązane</Button>
                  <Button size="sm" variant="destructive" className="gap-1" onClick={() => update.mutate({ id: report.id, status: "RESOLVED", hideAd: true })}><EyeOff className="h-4 w-4" /> Ukryj ofertę</Button>
                  <Button size="sm" variant="outline" className="gap-1" onClick={() => update.mutate({ id: report.id, status: "DISMISSED" })}><XCircle className="h-4 w-4" /> Oddal</Button>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
