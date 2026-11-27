<script setup lang="ts">
import { computed, ref } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { Loader2, Play, Rss, Trash2 } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import FormField from "@/components/ui/FormField.vue";
import {
  deleteNewsSource,
  fetchAggregatedItems,
  fetchAggregatorReport,
  fetchNewsSources,
  publishAggregatedItem,
  reviewAggregatedItem,
  runAggregatorCycle,
  saveNewsSource,
  testNewsSource,
  type AggregatedStatus,
  type SourceKind,
  type SourceTrust,
  type SourceInput,
} from "@/api/aggregator.api";
import { fetchCategories } from "@/api/posts.api";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const STATUS_FILTERS: { label: string; value: AggregatedStatus | undefined }[] = [
  { label: "Do przeglądu", value: "PENDING" },
  { label: "Opublikowane", value: "APPROVED" },
  { label: "Duplikaty", value: "DUPLICATE" },
  { label: "Odrzucone", value: "REJECTED" },
  { label: "Wszystkie", value: undefined },
];

const KIND_LABELS: Record<SourceKind, string> = {
  RSS: "Kanał RSS",
  API: "API serwisu",
  AGENCY: "Agencja prasowa",
  PARTNER: "Redakcja partnerska",
  OWN: "Materiały własne",
};

const TRUST_LABELS: Record<SourceTrust, string> = {
  PUBLIC_RSS: "Publiczny RSS",
  LICENSED: "Licencja komercyjna",
  PARTNER: "Umowa partnerska",
  OWN: "Treści własne",
};

const auth = useAuthStore();
const toast = useToastStore();
const queryClient = useQueryClient();
const token = computed(() => auth.token as string);

const status = ref<AggregatedStatus | undefined>("PENDING");
const draft = ref<SourceInput>({
  name: "",
  kind: "RSS",
  trust: "PUBLIC_RSS",
  url: "",
  isActive: true,
  allowFullText: false,
  maxPerCycle: 10,
});

const sourcesQuery = useQuery({
  queryKey: ["aggregator-sources"],
  queryFn: () => fetchNewsSources(token.value),
  enabled: computed(() => Boolean(token.value)),
});

const itemsQuery = useQuery({
  queryKey: ["aggregator-items", status],
  queryFn: () => fetchAggregatedItems(token.value, status.value),
  enabled: computed(() => Boolean(token.value)),
  refetchInterval: 60_000,
});

const reportQuery = useQuery({
  queryKey: ["aggregator-report"],
  queryFn: () => fetchAggregatorReport(token.value),
  enabled: computed(() => Boolean(token.value)),
  refetchInterval: 60_000,
});

const categoriesQuery = useQuery({ queryKey: ["categories"], queryFn: fetchCategories, retry: false });

const cycle = useMutation({
  mutationFn: () => runAggregatorCycle(token.value),
  onSuccess: (run) => {
    void queryClient.invalidateQueries({ queryKey: ["aggregator-items"] });
    void queryClient.invalidateQueries({ queryKey: ["aggregator-report"] });
    void queryClient.invalidateQueries({ queryKey: ["aggregator-sources"] });
    toast.success(`Cykl zakończony: ${run.stored} nowych, ${run.duplicates} duplikatów.`);
  },
  onError: (error: Error) => toast.error(error.message),
});

const saveSource = useMutation({
  mutationFn: () => saveNewsSource(token.value, draft.value),
  onSuccess: () => {
    void queryClient.invalidateQueries({ queryKey: ["aggregator-sources"] });
    toast.success("Źródło zapisane.");
    draft.value = {
      name: "",
      kind: "RSS",
      trust: "PUBLIC_RSS",
      url: "",
      isActive: true,
      allowFullText: false,
      maxPerCycle: 10,
    };
  },
  onError: (error: Error) => toast.error(error.message),
});

const removeSource = useMutation({
  mutationFn: (id: string) => deleteNewsSource(token.value, id),
  onSuccess: () => {
    void queryClient.invalidateQueries({ queryKey: ["aggregator-sources"] });
    toast.success("Źródło usunięte.");
  },
  onError: (error: Error) => toast.error(error.message),
});

const publish = useMutation({
  mutationFn: (id: string) => publishAggregatedItem(token.value, id),
  onSuccess: () => {
    void queryClient.invalidateQueries({ queryKey: ["aggregator-items"] });
    toast.success("Materiał opublikowany.");
  },
  onError: (error: Error) => toast.error(error.message),
});

const review = useMutation({
  mutationFn: (vars: { id: string; status: "APPROVED" | "REJECTED" | "DUPLICATE" }) =>
    reviewAggregatedItem(token.value, vars.id, vars.status),
  onSuccess: () => {
    void queryClient.invalidateQueries({ queryKey: ["aggregator-items"] });
    toast.success("Decyzja zapisana.");
  },
  onError: (error: Error) => toast.error(error.message),
});

const testSource = useMutation({
  mutationFn: (id: string) => testNewsSource(token.value, id),
  onSuccess: (result) => {
    void queryClient.invalidateQueries({ queryKey: ["aggregator-sources"] });
    if (result.ok) {
      toast.success(`Źródło odpowiada: ${result.entries} pozycji, np. „${result.sample}”.`);
    } else {
      toast.error("Źródło nie zwróciło żadnych pozycji — sprawdź adres i licencję.");
    }
  },
  onError: (error: Error) => toast.error(error.message),
});

const report = computed(() => reportQuery.data.value);
const sources = computed(() => sourcesQuery.data.value ?? []);
const items = computed(() => itemsQuery.data.value ?? []);

function statusTone(value: AggregatedStatus): string {
  if (value === "APPROVED") return "bg-emerald-500/15 text-emerald-700";
  if (value === "DUPLICATE") return "bg-amber-500/15 text-amber-700";
  if (value === "REJECTED") return "bg-rose-500/15 text-rose-700";
  return "bg-sky-500/15 text-sky-700";
}

function formatDate(value: string | null): string {
  if (!value) return "—";
  return new Date(value).toLocaleString("pl-PL", { dateStyle: "short", timeStyle: "short" });
}
</script>

<template>
  <div class="space-y-8">
    <header class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="text-3xl font-black">Agregator treści</h1>
        <p class="max-w-2xl text-muted-foreground">
          Co 5 minut serwis pobiera nowe materiały ze źródeł: kanałów RSS, API portali, agencji prasowych, redakcji
          partnerskich i materiałów własnych. Duplikaty są oznaczane automatycznie.
        </p>
      </div>
      <AppButton :disabled="cycle.isPending.value" class="gap-2" @click="cycle.mutate()">
        <Loader2 v-if="cycle.isPending.value" class="h-4 w-4 animate-spin" />
        <Play v-else class="h-4 w-4" />
        Uruchom cykl teraz
      </AppButton>
    </header>

    <section class="grid grid-cols-2 gap-3 md:grid-cols-4">
      <div class="rounded-xl border bg-card p-4">
        <p class="text-xs uppercase tracking-wide text-muted-foreground">Do przeglądu</p>
        <p class="mt-1 text-2xl font-black">{{ report?.pending ?? 0 }}</p>
      </div>
      <div class="rounded-xl border bg-card p-4">
        <p class="text-xs uppercase tracking-wide text-muted-foreground">Źródła aktywne</p>
        <p class="mt-1 text-2xl font-black">{{ report?.activeSources ?? 0 }} / {{ report?.sources ?? 0 }}</p>
      </div>
      <div class="rounded-xl border bg-card p-4">
        <p class="text-xs uppercase tracking-wide text-muted-foreground">Opublikowane (7 dni)</p>
        <p class="mt-1 text-2xl font-black">{{ report?.published7d ?? 0 }}</p>
      </div>
      <div class="rounded-xl border bg-card p-4">
        <p class="text-xs uppercase tracking-wide text-muted-foreground">Ostatni cykl</p>
        <p class="mt-1 text-sm font-semibold">{{ formatDate(report?.runs?.[0]?.startedAt ?? null) }}</p>
      </div>
    </section>

    <section class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h2 class="text-xl font-black">Kolejka materiałów</h2>
        <div class="flex flex-wrap gap-2">
          <AppButton
            v-for="filter in STATUS_FILTERS"
            :key="filter.label"
            size="sm"
            :variant="status === filter.value ? 'default' : 'outline'"
            @click="status = filter.value"
          >
            {{ filter.label }}
          </AppButton>
        </div>
      </div>

      <div v-if="itemsQuery.isLoading.value" class="flex items-center gap-2 rounded-xl border bg-card p-6 text-sm text-muted-foreground">
        <Loader2 class="h-4 w-4 animate-spin" /> Wczytywanie kolejki…
      </div>

      <div v-else-if="itemsQuery.isError.value" class="rounded-xl border border-destructive/40 bg-destructive/5 p-6 text-sm">
        Nie udało się pobrać kolejki.
        <AppButton variant="outline" size="sm" class="ml-3" @click="itemsQuery.refetch()">Spróbuj ponownie</AppButton>
      </div>

      <p v-else-if="items.length === 0" class="rounded-xl border border-dashed p-6 text-sm text-muted-foreground">
        Brak materiałów w tym widoku. Nowe pozycje pojawią się po kolejnym cyklu.
      </p>

      <ul v-else class="space-y-3">
        <li v-for="item in items" :key="item.id" class="rounded-xl border bg-card p-4">
          <div class="flex flex-wrap items-center gap-2 text-xs">
            <AppBadge :class="statusTone(item.status)">{{ item.status }}</AppBadge>
            <span class="font-semibold">{{ item.sourceName }}</span>
            <span class="text-muted-foreground">{{ formatDate(item.publishedAt) }}</span>
            <span v-if="item.similarity >= 0.6" class="text-amber-700">
              podobieństwo {{ Math.round(item.similarity * 100) }}%
            </span>
          </div>

          <h3 class="mt-2 text-lg font-bold leading-tight">{{ item.title }}</h3>
          <p class="mt-1 line-clamp-3 text-sm text-muted-foreground">{{ item.summary }}</p>

          <div class="mt-3 flex flex-wrap items-center gap-2">
            <a
              :href="item.url"
              target="_blank"
              rel="noopener noreferrer nofollow"
              class="text-xs font-semibold text-primary underline-offset-4 hover:underline"
            >
              Otwórz u źródła
            </a>
            <AppButton
              v-if="!item.postId"
              size="sm"
              :disabled="publish.isPending.value"
              @click="publish.mutate(item.id)"
            >
              Publikuj
            </AppButton>
            <AppButton
              v-if="item.status !== 'REJECTED'"
              size="sm"
              variant="outline"
              :disabled="review.isPending.value"
              @click="review.mutate({ id: item.id, status: 'REJECTED' })"
            >
              Odrzuć
            </AppButton>
            <AppButton
              v-if="item.status === 'PENDING'"
              size="sm"
              variant="outline"
              :disabled="review.isPending.value"
              @click="review.mutate({ id: item.id, status: 'DUPLICATE' })"
            >
              Oznacz duplikat
            </AppButton>
            <RouterLink
              v-if="item.postId"
              :to="`/editor/posts`"
              class="text-xs font-semibold text-emerald-700 underline-offset-4 hover:underline"
            >
              Opublikowany
            </RouterLink>
          </div>
        </li>
      </ul>
    </section>

    <section class="space-y-4">
      <h2 class="text-xl font-black">Źródła</h2>

      <form class="grid gap-3 rounded-xl border bg-card p-4 md:grid-cols-2" @submit.prevent="saveSource.mutate()">
        <FormField label="Nazwa" name="name" required>
          <AppInput v-model="draft.name" placeholder="np. PAP" />
        </FormField>
        <FormField label="Adres kanału / API" name="url" required>
          <AppInput v-model="draft.url" placeholder="https://…" />
        </FormField>
        <FormField label="Typ źródła" name="kind">
          <select v-model="draft.kind" class="h-10 w-full rounded-md border border-input bg-background px-3 text-sm">
            <option v-for="(label, value) in KIND_LABELS" :key="value" :value="value">{{ label }}</option>
          </select>
        </FormField>
        <FormField label="Licencja" name="trust">
          <select v-model="draft.trust" class="h-10 w-full rounded-md border border-input bg-background px-3 text-sm">
            <option v-for="(label, value) in TRUST_LABELS" :key="value" :value="value">{{ label }}</option>
          </select>
        </FormField>
        <FormField label="Kategoria domyślna" name="category">
          <select
            v-model="draft.defaultCategoryId"
            class="h-10 w-full rounded-md border border-input bg-background px-3 text-sm"
          >
            <option value="">Jak w źródle</option>
            <option v-for="category in categoriesQuery.data.value ?? []" :key="category.id" :value="category.id">
              {{ category.label }}
            </option>
          </select>
        </FormField>
        <FormField label="Limit na cykl" name="maxPerCycle">
          <AppInput v-model.number="draft.maxPerCycle" type="number" min="1" max="50" />
        </FormField>
        <label class="flex items-center gap-2 text-sm">
          <input v-model="draft.allowFullText" type="checkbox" class="h-4 w-4" />
          Pełna treść dozwolona licencją
        </label>
        <div class="flex items-end justify-end">
          <AppButton type="submit" :disabled="saveSource.isPending.value" class="gap-2">
            <Rss class="h-4 w-4" />
            Dodaj źródło
          </AppButton>
        </div>
      </form>

      <ul class="space-y-2">
        <li
          v-for="source in sources"
          :key="source.id"
          class="flex flex-wrap items-center justify-between gap-3 rounded-xl border bg-card p-3 text-sm"
        >
          <div class="min-w-0">
            <p class="font-semibold">
              {{ source.name }}
              <span class="ml-2 text-xs font-normal text-muted-foreground">
                {{ KIND_LABELS[source.kind] }} · {{ TRUST_LABELS[source.trust] }}
              </span>
            </p>
            <p class="truncate text-xs text-muted-foreground">{{ source.url }}</p>
            <p v-if="source.lastError" class="mt-1 text-xs text-destructive">{{ source.lastError }}</p>
          </div>
          <div class="flex items-center gap-3 text-xs text-muted-foreground">
            <span>{{ source.isActive ? "aktywne" : "wyłączone" }}</span>
            <span>pobrano {{ source.fetchedCount }}</span>
            <span>opublikowano {{ source.publishedCount }}</span>
            <span>{{ formatDate(source.lastFetchedAt) }}</span>
            <AppButton
              size="sm"
              variant="outline"
              :disabled="testSource.isPending.value"
              @click="testSource.mutate(source.id)"
            >
              Test
            </AppButton>
            <AppButton
              size="sm"
              variant="ghost"
              :disabled="removeSource.isPending.value"
              @click="removeSource.mutate(source.id)"
            >
              <Trash2 class="h-4 w-4" />
            </AppButton>
          </div>
        </li>
      </ul>
    </section>

    <section v-if="report?.runs?.length" class="space-y-3">
      <h2 class="text-xl font-black">Historia cykli</h2>
      <div class="overflow-x-auto rounded-xl border bg-card">
        <table class="w-full text-sm">
          <thead class="bg-muted/50 text-left text-xs uppercase tracking-wide text-muted-foreground">
            <tr>
              <th class="px-3 py-2">Start</th>
              <th class="px-3 py-2">Źródła</th>
              <th class="px-3 py-2">Pobrano</th>
              <th class="px-3 py-2">Zapisano</th>
              <th class="px-3 py-2">Duplikaty</th>
              <th class="px-3 py-2">Auto-publikacje</th>
              <th class="px-3 py-2">Błędy</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="run in report.runs" :key="run.id" class="border-t">
              <td class="px-3 py-2">{{ formatDate(run.startedAt) }}</td>
              <td class="px-3 py-2">{{ run.sources }}</td>
              <td class="px-3 py-2">{{ run.fetched }}</td>
              <td class="px-3 py-2">{{ run.stored }}</td>
              <td class="px-3 py-2">{{ run.duplicates }}</td>
              <td class="px-3 py-2">{{ run.autoPublished }}</td>
              <td class="px-3 py-2" :class="run.errors > 0 ? 'text-destructive' : ''">{{ run.errors }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
