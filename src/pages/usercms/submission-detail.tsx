import { Link, useParams } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { ArrowLeft, MapPin } from "lucide-react";
import { Card, CardContent } from "@/components/ui/card";
import { StatusBadge } from "@/components/UserDashboard/StatusBadge";
import { useAuth } from "@/contexts/AuthContext";
import { fetchSubmission } from "@/Api/service/submissions.service";
import type { SubmissionStatus } from "@/lib/temporary-mock/mock";

export default function SubmissionDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { getToken } = useAuth();

  const { data, isLoading, isError } = useQuery({
    queryKey: ["submission", id],
    enabled: Boolean(id),
    queryFn: async () => {
      const token = await getToken();
      if (!token || !id) throw new Error("Brak danych");
      return fetchSubmission(token, id);
    },
  });

  if (isLoading) return <p>Ładowanie…</p>;
  if (isError || !data) return <p>Nie znaleziono zgłoszenia.</p>;

  return (
    <div className="space-y-6 max-w-2xl">
      <Link
        to="/user/history"
        className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-primary"
      >
        <ArrowLeft className="h-4 w-4" />
        Historia zgłoszeń
      </Link>

      <div className="flex justify-between items-start gap-4">
        <h1 className="text-2xl font-black">Szczegóły zgłoszenia</h1>
        <StatusBadge status={data.status as SubmissionStatus} />
      </div>

      <Card>
        <CardContent className="p-6 space-y-4">
          <p className="flex items-center gap-2 font-semibold">
            <MapPin className="h-4 w-4" />
            {data.locationName}
          </p>
          <p className="text-sm text-muted-foreground">
            {data.date} {data.time}
          </p>
          <p className="leading-relaxed">{data.description}</p>
          {data.rejectionNote && (
            <p className="text-sm text-destructive border-t pt-4">{data.rejectionNote}</p>
          )}
          {data.articleLink && (
            <Link to={data.articleLink} className="text-primary font-semibold text-sm hover:underline">
              Zobacz opublikowany artykuł
            </Link>
          )}
          {data.images && data.images.length > 0 && (
            <div className="grid grid-cols-2 gap-2 pt-2">
              {data.images.map((url, i) => (
                <img key={i} src={url} alt="" className="rounded-lg object-cover w-full aspect-video" />
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
