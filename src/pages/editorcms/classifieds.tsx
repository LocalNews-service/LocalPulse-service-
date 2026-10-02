import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Link, useSearchParams } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { useAuth } from "@/contexts/AuthContext";
import { fetchEditorClassifieds, reviewClassified } from "@/Api/service/classifieds.service";
import { ModerationQueue } from "@/components/editor/ModerationQueue";
import { toast } from "sonner";

export default function EditorClassifiedsPage() {
  const [params] = useSearchParams();
  const status = params.get("status") ?? undefined;
  const { getToken } = useAuth();
  const queryClient = useQueryClient();

  const { data: items = [], isLoading } = useQuery({
    queryKey: ["editor-classifieds", status],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorClassifieds(token, status);
    },
  });

  const review = useMutation({
    mutationFn: async ({ id, action }: { id: string; action: "approve" | "reject" }) => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return reviewClassified(token, id, { action });
    },
    onSuccess: (_, vars) => {
      queryClient.invalidateQueries({ queryKey: ["editor-classifieds"] });
      queryClient.invalidateQueries({ queryKey: ["editor-overview"] });
      toast.success(vars.action === "approve" ? "Ogłoszenie opublikowane." : "Ogłoszenie odrzucone.");
    },
    onError: (err: Error) => toast.error(err.message),
  });

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-black">Moderacja ogłoszeń</h1>
        <p className="text-muted-foreground">Zatwierdzaj lub odrzucaj ogłoszenia użytkowników.</p>
      </div>

      <div className="flex gap-2 flex-wrap">
        {[
          { label: "Wszystkie", value: undefined },
          { label: "Oczekujące", value: "PENDING" },
          { label: "Opublikowane", value: "PUBLISHED" },
          { label: "Odrzucone", value: "REJECTED" },
        ].map((f) => (
          <Button key={f.label} variant={status === f.value ? "default" : "outline"} size="sm" asChild>
            <Link to={f.value ? `/editor/classifieds?status=${f.value}` : "/editor/classifieds"}>
              {f.label}
            </Link>
          </Button>
        ))}
      </div>

      <ModerationQueue
        items={items}
        isLoading={isLoading}
        emptyLabel="Brak ogłoszeń w tym filtrze."
        onReview={(id, action) => review.mutate({ id, action })}
        isPending={review.isPending}
      />
    </div>
  );
}
