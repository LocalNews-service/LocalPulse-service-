<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { useMutation, useQuery } from "@tanstack/vue-query";
import { ArrowLeft, Loader2 } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import AppSelect from "@/components/ui/AppSelect.vue";
import LocationPickerMap from "@/components/cms/LocationPickerMap.vue";
import { createPost, fetchEditorCategories } from "@/api/editor.api";
import { checkDeskTitle, type DeskCheck } from "@/api/aggregator.api";
import type { PostPayload } from "@/api/editor.api";
import { BILGORAJ_CENTER } from "@/lib/geo";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import type { Severity } from "@/types";

const router = useRouter();
const auth = useAuthStore();
const toast = useToastStore();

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
  location: "Biłgoraj",
  lat: BILGORAJ_CENTER[0] as number,
  lng: BILGORAJ_CENTER[1] as number,
  imageUrl: "",
  isBreaking: false,
  isLive: false,
});

const errors = ref<Record<string, string>>({});
const duplicate = ref<DeskCheck | null>(null);
const checking = ref(false);

const categoriesQuery = useQuery({
  queryKey: ["editor", "categories"],
  queryFn: () => fetchEditorCategories(auth.token as string),
  staleTime: 60_000,
});

const categoryOptions = computed(() => [
  { value: "", label: "Wybierz kategorię" },
  ...(categoriesQuery.data.value ?? []).map((category) => ({ value: category.id, label: category.label })),
]);

const coordinates = computed(() => ({ lat: form.value.lat, lng: form.value.lng }));

const saveMutation = useMutation({
  mutationFn: (payload: PostPayload) => createPost(auth.token as string, payload),
  onSuccess: (post) => {
    toast.success("Artykuł opublikowany");
    void router.push(`/artykuly/${post.slug}`);
  },
  onError: (error: Error) => toast.error(error.message),
});

function validate(): boolean {
  const next: Record<string, string> = {};
  if (form.value.title.trim().length < 5) next.title = "Tytuł musi mieć minimum 5 znaków.";
  if (form.value.summary.trim().length < 10) next.summary = "Lead musi mieć minimum 10 znaków.";
  if (form.value.content.trim().length < 30) next.content = "Treść musi mieć minimum 30 znaków.";
  if (!form.value.categoryId) next.categoryId = "Wybierz kategorię.";
  if (!form.value.location.trim()) next.location = "Podaj lokalizację.";
  errors.value = next;
  return Object.keys(next).length === 0;
}

function setCoordinates(coords: { lat: number; lng: number } | null): void {
  if (!coords) return;
  form.value.lat = coords.lat;
  form.value.lng = coords.lng;
}

async function checkTitle(): Promise<void> {
  const title = form.value.title.trim();
  if (title.length < 5) {
    duplicate.value = null;
    return;
  }

  checking.value = true;
  try {
    const result = await checkDeskTitle(auth.token as string, title);
    duplicate.value = result.duplicate ? result : null;
  } catch {
    duplicate.value = null;
  } finally {
    checking.value = false;
  }
}

function onSubmit(): void {
  if (!validate()) return;
  if (duplicate.value) {
    toast.error("Podobny artykuł już jest w serwisie — zmień tytuł albo świadomie opublikuj ponownie.");
    return;
  }
  saveMutation.mutate({
    title: form.value.title.trim(),
    summary: form.value.summary.trim(),
    content: form.value.content.trim(),
    categoryId: form.value.categoryId,
    severity: form.value.severity,
    location: form.value.location.trim(),
    lat: form.value.lat,
    lng: form.value.lng,
    imageUrl: form.value.imageUrl || undefined,
    isBreaking: form.value.isBreaking,
    isLive: form.value.isLive,
  });
}
</script>

<template>
  <div class="max-w-3xl space-y-6">
    <AppButton variant="ghost" size="sm" to="/editor/posts">
      <ArrowLeft class="h-4 w-4" /> Wróć do listy
    </AppButton>

    <div>
      <h1 class="text-2xl font-black">Nowy artykuł</h1>
      <p class="mt-1 text-sm text-muted-foreground">Publikacja trafia od razu na stronę i na mapę zdarzeń.</p>
    </div>

    <form class="space-y-4" novalidate @submit.prevent="onSubmit">
      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Tytuł</label>
        <AppInput v-model="form.title" data-testid="post-title" @blur="checkTitle" />
        <p v-if="errors.title" class="mt-1 text-xs font-bold text-destructive">{{ errors.title }}</p>
        <p v-if="checking" class="mt-1 text-xs text-muted-foreground">Sprawdzam, czy temat już jest w serwisie…</p>
        <div
          v-else-if="duplicate"
          class="mt-1 flex flex-wrap items-center gap-2 rounded-lg border border-amber-500/40 bg-amber-500/10 p-2 text-xs text-amber-800"
        >
          <span>
            Podobny artykuł już istnieje ({{ Math.round(duplicate.similarity * 100) }}%): „{{ duplicate.match }}”.
          </span>
          <button type="button" class="font-bold underline" @click="duplicate = null">Publikuj mimo to</button>
        </div>
      </div>

      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Lead</label>
        <textarea v-model="form.summary" rows="2" class="w-full rounded-md border border-input bg-background p-2 text-sm" />
        <p v-if="errors.summary" class="mt-1 text-xs font-bold text-destructive">{{ errors.summary }}</p>
      </div>

      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Treść</label>
        <textarea v-model="form.content" rows="10" class="w-full rounded-md border border-input bg-background p-2 text-sm" />
        <p v-if="errors.content" class="mt-1 text-xs font-bold text-destructive">{{ errors.content }}</p>
      </div>

      <div class="grid gap-3 md:grid-cols-2">
        <div>
          <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Kategoria</label>
          <AppSelect v-model="form.categoryId" :options="categoryOptions" data-testid="post-category" />
          <p v-if="errors.categoryId" class="mt-1 text-xs font-bold text-destructive">{{ errors.categoryId }}</p>
        </div>
        <div>
          <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Waga zdarzenia</label>
          <AppSelect v-model="form.severity" :options="SEVERITY_OPTIONS" />
        </div>
      </div>

      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Lokalizacja</label>
        <AppInput v-model="form.location" />
        <p v-if="errors.location" class="mt-1 text-xs font-bold text-destructive">{{ errors.location }}</p>
      </div>

      <LocationPickerMap :model-value="coordinates" @update:model-value="setCoordinates" />

      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Zdjęcie (URL)</label>
        <AppInput v-model="form.imageUrl" placeholder="https://…" />
      </div>

      <div class="flex flex-wrap gap-6">
        <label class="flex items-center gap-2 text-sm font-medium">
          <input v-model="form.isBreaking" type="checkbox" class="h-4 w-4 rounded border-input" />
          Wiadomość pilna
        </label>
        <label class="flex items-center gap-2 text-sm font-medium">
          <input v-model="form.isLive" type="checkbox" class="h-4 w-4 rounded border-input" />
          Relacja na żywo
        </label>
      </div>

      <div class="flex justify-end gap-3">
        <AppButton variant="outline" to="/editor/posts">Anuluj</AppButton>
        <AppButton type="submit" :disabled="saveMutation.isPending.value" data-testid="post-submit">
          <Loader2 v-if="saveMutation.isPending.value" class="h-4 w-4 animate-spin" />
          Opublikuj
        </AppButton>
      </div>
    </form>
  </div>
</template>
