import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Link, useSearchParams } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { useAuth } from "@/contexts/AuthContext";
import { fetchEditorBusinesses, reviewBusiness } from "@/Api/service/business.service";
import { ModerationQueue } from "@/components/editor/ModerationQueue";
import { toast } from "sonner";

export default function EditorBusinessPage() {
  const [params] = useSearchParams();
  const status = params.get("status") ?? undefined;
  const { getToken } = useAuth();
  const queryClient = useQueryClient();

  const { data: items = [], isLoading } = useQuery({
    queryKey: ["editor-business", status],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorBusinesses(token, status);
    },
  });

  const review = useMutation({
    mutationFn: async ({ id, action }: { id: string; action: "approve" | "reject" }) => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return reviewBusiness(token, id, { action });
    },
    onSuccess: (_, vars) => {
      queryClient.invalidateQueries({ queryKey: ["editor-business"] });
      queryClient.invalidateQueries({ queryKey: ["editor-overview"] });
      toast.success(vars.action === "approve" ? "Firma opublikowana." : "Wpis odrzucony.");
    },
    onError: (err: Error) => toast.error(err.message),
  });

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-black">Moderacja katalogu firm</h1>
        <p className="text-muted-foreground">Zatwierdzaj wpisy firm dodane przez użytkowników.</p>
      </div>

      <div className="flex gap-2 flex-wrap">
        {[
          { label: "Wszystkie", value: undefined },
          { label: "Oczekujące", value: "PENDING" },
          { label: "Opublikowane", value: "PUBLISHED" },
          { label: "Odrzucone", value: "REJECTED" },
        ].map((f) => (
          <Button key={f.label} variant={status === f.value ? "default" : "outline"} size="sm" asChild>
            <Link to={f.value ? `/editor/business?status=${f.value}` : "/editor/business"}>
              {f.label}
            </Link>
          </Button>
        ))}
      </div>

      <ModerationQueue
        items={items.map((b) => ({ ...b, title: b.name, location: b.address }))}
        isLoading={isLoading}
        emptyLabel="Brak wpisów w tym filtrze."
        onReview={(id, action) => review.mutate({ id, action })}
        isPending={review.isPending}
      />
    </div>
  );
}
