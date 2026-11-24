<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useMutation, useQuery } from "@tanstack/vue-query";
import { ArrowLeft, Loader2, Wand2 } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import AppSelect from "@/components/ui/AppSelect.vue";
import { fetchEditorCategories, fetchSubmissionDraft } from "@/api/editor.api";
import type { PostPayload } from "@/api/editor.api";
import { publishSubmissionPost } from "@/api/publish.api";
import { BILGORAJ_CENTER } from "@/lib/geo";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import type { Severity } from "@/types";

const route = useRoute();
const router = useRouter();
const auth = useAuthStore();
const toast = useToastStore();

const submissionId = computed(() => String(route.params.submissionId ?? ""));

const SEVERITY_OPTIONS: { value: Severity; label: string }[] = [
  { value: "low", label: "Niski" },
  { value: "medium", label: "Średni" },
  { value: "high", label: "Wysoki" },
  { value: "critical", label: "Krytyczny" },
];

const form = ref({
  title: "",
  summary: "",
  content: "",
  categoryId: "",
  severity: "low" as Severity,
  location: "",
  lat: BILGORAJ_CENTER[0] as number,
  lng: BILGORAJ_CENTER[1] as number,
  imageUrl: "",
});

const draftQuery = useQuery({
  queryKey: computed(() => ["editor", "draft", submissionId.value]),
  queryFn: () => fetchSubmissionDraft(auth.token as string, submissionId.value),
  enabled: computed(() => Boolean(submissionId.value)),
});

const categoriesQuery = useQuery({
  queryKey: ["editor", "categories"],
  queryFn: () => fetchEditorCategories(auth.token as string),
  staleTime: 60_000,
});

const categoryOptions = computed(() => [
  { value: "", label: "Wybierz kategorię" },
  ...(categoriesQuery.data.value ?? []).map((category) => ({ value: category.id, label: category.label })),
]);

watch(
  () => draftQuery.data.value,
  (draft) => {
    if (!draft) return;
    form.value = {
      title: draft.suggestedPost.title,
      summary: draft.suggestedPost.summary,
      content: draft.suggestedPost.content,
      categoryId: draft.suggestedPost.categoryId,
      severity: draft.suggestedPost.severity,
      location: draft.suggestedPost.location,
      lat: draft.suggestedPost.lat,
      lng: draft.suggestedPost.lng,
      imageUrl: draft.suggestedPost.imageUrl ?? "",
    };
  },
  { immediate: true },
);

const publishMutation = useMutation({
  mutationFn: (payload: PostPayload) =>
    publishSubmissionPost(auth.token as string, submissionId.value, payload),
  onSuccess: () => {
    toast.success("Post opublikowany i zgłoszenie zatwierdzone");
    void router.push("/editor/submissions");
  },
  onError: (error: Error) => toast.error(error.message),
});

function onSubmit(): void {
  publishMutation.mutate({
    ...form.value,
    submissionId: submissionId.value,
    imageUrl: form.value.imageUrl || undefined,
  });
}
</script>

<template>
  <div class="max-w-3xl space-y-6">
    <AppButton variant="ghost" size="sm" to="/editor/submissions">
      <ArrowLeft class="h-4 w-4" /> Wróć do zgłoszeń
    </AppButton>

    <div>
      <h1 class="text-2xl font-black">Publikuj post ze zgłoszenia</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        Szkic wygenerowany automatycznie na podstawie zgłoszenia użytkownika. Sprawdź i opublikuj.
      </p>
    </div>

    <p v-if="draftQuery.isLoading.value" class="text-sm text-muted-foreground">Ładowanie szkicu…</p>

    <form v-else class="space-y-4" @submit.prevent="onSubmit">
      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Tytuł</label>
        <AppInput v-model="form.title" data-testid="compose-title" />
      </div>
      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Lead</label>
        <textarea v-model="form.summary" rows="2" class="w-full rounded-md border border-input bg-background p-2 text-sm" />
      </div>
      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Treść</label>
        <textarea v-model="form.content" rows="10" class="w-full rounded-md border border-input bg-background p-2 text-sm" />
      </div>
      <div class="grid gap-3 md:grid-cols-2">
        <div>
          <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Kategoria</label>
          <AppSelect v-model="form.categoryId" :options="categoryOptions" />
        </div>
        <div>
          <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Waga</label>
          <AppSelect v-model="form.severity" :options="SEVERITY_OPTIONS" />
        </div>
      </div>
      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Lokalizacja</label>
        <AppInput v-model="form.location" />
      </div>
      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Zdjęcie (URL)</label>
        <AppInput v-model="form.imageUrl" placeholder="https://…" />
      </div>

      <div class="flex justify-end gap-3">
        <AppButton variant="outline" to="/editor/submissions">Anuluj</AppButton>
        <AppButton type="submit" :disabled="publishMutation.isPending.value" data-testid="compose-publish">
          <Loader2 v-if="publishMutation.isPending.value" class="h-4 w-4 animate-spin" />
          <Wand2 v-else class="h-4 w-4" />
          Opublikuj
        </AppButton>
      </div>
    </form>
  </div>
</template>
