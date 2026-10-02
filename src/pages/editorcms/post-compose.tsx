import { useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useAuth } from "@/contexts/AuthContext";
import {
  fetchCategories,
  fetchLocalities,
  fetchSubmissionPostDraft,
  publishPost,
  type PostDraftInput,
} from "@/Api/service/editor.service";
import { PostEditorForm } from "@/components/EditorDashboard/PostEditorForm";
import { toast } from "sonner";

const emptyDraft: PostDraftInput = {
  title: "",
  summary: "",
  content: "",
  categoryId: "accident",
  severity: "medium",
  location: "Biłgoraj",
  lat: 50.541,
  lng: 22.722,
  imageUrl: "",
  isBreaking: false,
  isLive: true,
  localitySlugs: ["bilgoraj"],
};

export default function EditorPostComposePage() {
  const { submissionId } = useParams<{ submissionId?: string }>();
  const navigate = useNavigate();
  const { getToken } = useAuth();

  const { data: categories = [] } = useQuery({
    queryKey: ["categories"],
    queryFn: fetchCategories,
  });

  const { data: localities = [] } = useQuery({
    queryKey: ["localities"],
    queryFn: fetchLocalities,
  });

  const { data, isLoading } = useQuery({
    queryKey: ["post-draft", submissionId],
    enabled: Boolean(submissionId),
    queryFn: async () => {
      const token = await getToken();
      if (!token || !submissionId) throw new Error("Brak danych");
      return fetchSubmissionPostDraft(token, submissionId);
    },
  });

  const publish = useMutation({
    mutationFn: async (payload: Parameters<typeof publishPost>[1]) => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return publishPost(token, payload);
    },
    onSuccess: (post) => {
      toast.success("Post opublikowany na stronie głównej i mapie na żywo.");
      navigate(`/artykuly/${post.slug}`);
    },
    onError: (err: Error) => toast.error(err.message),
  });

  if (submissionId && (isLoading || !data)) {
    return <p>Ładowanie szkicu posta…</p>;
  }

  const defaultValues = data?.suggestedPost ?? emptyDraft;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-black">
          {submissionId ? "Publikuj post ze zgłoszenia" : "Napisz nowy artykuł"}
        </h1>
        <p className="text-muted-foreground">
          {submissionId
            ? `Na podstawie zgłoszenia: ${data?.submission.locationName}`
            : "Artykuł możesz przypisać do rejonu i współrzędnych, dzięki czemu pojawi się na mapie na żywo."}
        </p>
      </div>

      <PostEditorForm
        defaultValues={defaultValues}
        categories={categories}
        localities={localities}
        isSubmitting={publish.isPending}
        onSubmit={async (values) => {
          await publish.mutateAsync({
            ...values,
            submissionId: data?.suggestedPost.submissionId ?? submissionId,
          });
        }}
      />
    </div>
  );
}
