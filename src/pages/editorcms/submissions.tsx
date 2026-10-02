import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Link, useSearchParams } from "react-router-dom";
import { Card, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { StatusBadge } from "@/components/UserDashboard/StatusBadge";
import { useAuth } from "@/contexts/AuthContext";
import {
  fetchEditorSubmissions,
  reviewSubmission,
} from "@/Api/service/editor.service";
import { toast } from "sonner";
import type { SubmissionStatus } from "@/lib/temporary-mock/mock";

export default function EditorSubmissionsPage() {
  const [params] = useSearchParams();
  const status = params.get("status") ?? undefined;
  const { getToken } = useAuth();
  const queryClient = useQueryClient();

  const { data: submissions = [], isLoading } = useQuery({
    queryKey: ["editor-submissions", status],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorSubmissions(token, status);
    },
  });

  const review = useMutation({
    mutationFn: async ({
      id,
      action,
    }: {
      id: string;
      action: "approve" | "reject";
    }) => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return reviewSubmission(token, id, action);
    },
    onSuccess: (_, vars) => {
      queryClient.invalidateQueries({ queryKey: ["editor-submissions"] });
      queryClient.invalidateQueries({ queryKey: ["editor-overview"] });
      if (vars.action === "approve") {
        toast.success("Zgłoszenie zatwierdzone — możesz napisać post.");
      } else {
        toast.success("Zgłoszenie odrzucone.");
      }
    },
    onError: (err: Error) => toast.error(err.message),
  });

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-black">Weryfikacja zgłoszeń</h1>
        <p className="text-muted-foreground">
          Zatwierdź zgłoszenie, a następnie przejdź do pisania posta.
        </p>
      </div>

      <div className="flex gap-2 flex-wrap">
        {[
          { label: "Wszystkie", value: undefined },
          { label: "Oczekujące", value: "PENDING" },
          { label: "Zatwierdzone", value: "APPROVED" },
          { label: "Opublikowane", value: "PUBLISHED" },
          { label: "Odrzucone", value: "REJECTED" },
        ].map((f) => (
          <Button
            key={f.label}
            variant={status === f.value ? "default" : "outline"}
            size="sm"
            asChild
          >
            <Link to={f.value ? `/editor/submissions?status=${f.value}` : "/editor/submissions"}>
              {f.label}
            </Link>
          </Button>
        ))}
      </div>

      {isLoading ? (
        <p>Ładowanie…</p>
      ) : submissions.length === 0 ? (
        <p className="text-muted-foreground">Brak zgłoszeń w tym filtrze.</p>
      ) : (
        <div className="space-y-4">
          {submissions.map((s) => (
            <Card key={s.id} className="border-none shadow-sm">
              <CardContent className="p-6 flex flex-col md:flex-row md:items-center justify-between gap-4">
                <div className="space-y-2">
                  <StatusBadge status={s.status as SubmissionStatus} />
                  <p className="font-semibold">{s.locationName}</p>
                  <p className="text-sm text-muted-foreground line-clamp-2">{s.description}</p>
                  <p className="text-xs text-muted-foreground">
                    {s.user?.name ?? s.name} · {s.user?.email ?? s.email} · {s.date} {s.time}
                  </p>
                </div>
                <div className="flex flex-wrap gap-2">
                  {s.statusCode === "PENDING" && (
                    <>
                      <Button
                        size="sm"
                        onClick={() => review.mutate({ id: s.id, action: "approve" })}
                        disabled={review.isPending}
                      >
                        Zatwierdź
                      </Button>
                      <Button
                        size="sm"
                        variant="destructive"
                        onClick={() => review.mutate({ id: s.id, action: "reject" })}
                        disabled={review.isPending}
                      >
                        Odrzuć
                      </Button>
                    </>
                  )}
                  {(s.statusCode === "APPROVED" || s.statusCode === "PUBLISHED") && (
                    <Button size="sm" asChild>
                      <Link to={`/editor/posts/compose/${s.id}`}>
                        {s.statusCode === "PUBLISHED" ? "Edytuj post" : "Napisz post"}
                      </Link>
                    </Button>
                  )}
                  {s.articleLink && (
                    <Button size="sm" variant="outline" asChild>
                      <Link to={s.articleLink} target="_blank">
                        Podgląd artykułu
                      </Link>
                    </Button>
                  )}
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
