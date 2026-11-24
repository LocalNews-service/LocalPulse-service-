<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { Loader2, Save } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import { fetchEditorSitePages, fetchEditorSitePage, upsertSitePage } from "@/api/site-pages.api";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import type { SitePageSection } from "@/types";

const auth = useAuthStore();
const toast = useToastStore();
const queryClient = useQueryClient();

const selectedSlug = ref("");

const pagesQuery = useQuery({
  queryKey: ["editor", "site-pages"],
  queryFn: () => fetchEditorSitePages(auth.token as string),
  staleTime: 30_000,
});

const pages = computed(() => pagesQuery.data.value ?? []);

watch(
  pages,
  (value) => {
    if (!selectedSlug.value && value.length > 0) selectedSlug.value = value[0].slug;
  },
  { immediate: true },
);

const pageQuery = useQuery({
  queryKey: computed(() => ["editor", "site-page", selectedSlug.value]),
  queryFn: () => fetchEditorSitePage(auth.token as string, selectedSlug.value),
  enabled: computed(() => Boolean(selectedSlug.value)),
  staleTime: 10_000,
});

const form = ref({
  title: "",
  description: "",
  isPublished: true,
  sections: [] as SitePageSection[],
});

watch(
  () => pageQuery.data.value,
  (page) => {
    if (!page) return;
    form.value = {
      title: page.title,
      description: page.description,
      isPublished: page.isPublished,
      sections: page.sections.map((section) => ({
        heading: section.heading,
        paragraphs: [...section.paragraphs],
        list: section.list ? [...section.list] : undefined,
      })),
    };
  },
  { immediate: true },
);

const saveMutation = useMutation({
  mutationFn: () =>
    upsertSitePage(auth.token as string, selectedSlug.value, {
      title: form.value.title,
      description: form.value.description,
      isPublished: form.value.isPublished,
      sections: form.value.sections,
    }),
  onSuccess: () => {
    toast.success("Strona zapisana");
    void queryClient.invalidateQueries({ queryKey: ["editor", "site-pages"] });
    void queryClient.invalidateQueries({ queryKey: ["site-page", selectedSlug.value] });
  },
  onError: (error: Error) => toast.error(error.message),
});

function addSection(): void {
  form.value.sections.push({ heading: "", paragraphs: [""] });
}

function removeSection(index: number): void {
  form.value.sections = form.value.sections.filter((_, position) => position !== index);
}

function addParagraph(sectionIndex: number): void {
  form.value.sections[sectionIndex].paragraphs.push("");
}

function setParagraph(sectionIndex: number, paragraphIndex: number, value: string): void {
  form.value.sections[sectionIndex].paragraphs[paragraphIndex] = value;
}

function removeParagraph(sectionIndex: number, paragraphIndex: number): void {
  const section = form.value.sections[sectionIndex];
  section.paragraphs = section.paragraphs.filter((_, position) => position !== paragraphIndex);
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 class="text-2xl font-black">Strony informacyjne</h1>
        <p class="mt-1 text-sm text-muted-foreground">Treści stron: o nas, redakcja, reklama, kontakt, regulamin.</p>
      </div>
      <div class="flex items-end gap-2">
        <div>
          <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Strona</label>
          <select
            v-model="selectedSlug"
            class="h-10 rounded-md border border-input bg-background px-3 text-sm"
            data-testid="site-page-select"
          >
            <option v-for="page in pages" :key="page.slug" :value="page.slug">{{ page.slug }}</option>
          </select>
        </div>
        <AppButton :disabled="saveMutation.isPending.value || !selectedSlug" @click="saveMutation.mutate()">
          <Loader2 v-if="saveMutation.isPending.value" class="h-4 w-4 animate-spin" />
          <Save v-else class="h-4 w-4" />
          Zapisz
        </AppButton>
      </div>
    </div>

    <p v-if="!pages.length && !pagesQuery.isLoading.value" class="text-sm text-muted-foreground">
      Brak stron w bazie.
    </p>

    <div v-if="selectedSlug" class="space-y-4 rounded-2xl border bg-card p-6 shadow-sm">
      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Tytuł</label>
        <AppInput v-model="form.title" data-testid="site-page-title" />
      </div>
      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Opis</label>
        <AppInput v-model="form.description" />
      </div>
      <label class="flex items-center gap-2 text-sm font-medium">
        <input v-model="form.isPublished" type="checkbox" class="h-4 w-4 rounded border-input" />
        Opublikowana
      </label>

      <div class="space-y-4 border-t pt-4">
        <div class="flex items-center justify-between">
          <h2 class="font-bold">Sekcje</h2>
          <AppButton size="sm" variant="outline" @click="addSection">Dodaj sekcję</AppButton>
        </div>

        <div
          v-for="(section, sectionIndex) in form.sections"
          :key="sectionIndex"
          class="space-y-3 rounded-xl bg-muted/40 p-4"
        >
          <div class="flex items-center gap-2">
            <AppInput v-model="section.heading" placeholder="Nagłówek sekcji" />
            <AppButton size="sm" variant="ghost" @click="removeSection(sectionIndex)">Usuń</AppButton>
          </div>
          <div v-for="(_, paragraphIndex) in section.paragraphs" :key="paragraphIndex" class="flex items-start gap-2">
            <textarea
              :value="section.paragraphs[paragraphIndex]"
              rows="3"
              class="w-full rounded-md border border-input bg-background p-2 text-sm"
              @input="setParagraph(sectionIndex, paragraphIndex, ($event.target as HTMLTextAreaElement).value)"
            />
            <AppButton size="sm" variant="ghost" @click="removeParagraph(sectionIndex, paragraphIndex)">×</AppButton>
          </div>
          <AppButton size="sm" variant="ghost" @click="addParagraph(sectionIndex)">Dodaj akapit</AppButton>
        </div>
      </div>
    </div>
  </div>
</template>
