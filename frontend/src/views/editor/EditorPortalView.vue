<script setup lang="ts">
import { computed, ref } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { Plus, Trash2 } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import {
  createPortalBlock,
  deletePortalBlock,
  fetchEditorPortalBlocks,
  updatePortalBlock,
} from "@/api/portal.api";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import type { PortalBlock, PortalBlockPosition, PortalBlockType } from "@/types";

const auth = useAuthStore();
const toast = useToastStore();
const queryClient = useQueryClient();

const BLOCK_TYPES: { value: PortalBlockType; label: string }[] = [
  { value: "nav_link", label: "Link nawigacyjny" },
  { value: "widget_weather", label: "Widget pogody" },
  { value: "widget_most_read", label: "Najczęściej czytane" },
  { value: "widget_events", label: "Wydarzenia" },
  { value: "widget_poll", label: "Sonda" },
  { value: "ad_banner", label: "Baner reklamowy" },
  { value: "magazine_cover", label: "Okładka magazynu" },
];

const POSITIONS: { value: PortalBlockPosition; label: string }[] = [
  { value: "left", label: "Lewa kolumna" },
  { value: "right", label: "Prawa kolumna" },
];

const blocksQuery = useQuery({
  queryKey: ["editor", "portal", "blocks"],
  queryFn: () => fetchEditorPortalBlocks(auth.token as string),
  staleTime: 15_000,
});

const blocks = computed(() => blocksQuery.data.value ?? []);

const draft = ref({
  type: "nav_link" as PortalBlockType,
  position: "right" as PortalBlockPosition,
  label: "",
  href: "",
});

const invalidate = () => queryClient.invalidateQueries({ queryKey: ["editor", "portal", "blocks"] });

const createMutation = useMutation({
  mutationFn: () =>
    createPortalBlock(auth.token as string, {
      type: draft.value.type,
      position: draft.value.position,
      label: draft.value.label,
      href: draft.value.href || null,
      sortOrder: blocks.value.length,
      isActive: true,
    }),
  onSuccess: () => {
    draft.value.label = "";
    draft.value.href = "";
    toast.success("Blok dodany");
    void invalidate();
  },
  onError: (error: Error) => toast.error(error.message),
});

const updateMutation = useMutation({
  mutationFn: (payload: { id: string; patch: Partial<PortalBlock> }) =>
    updatePortalBlock(auth.token as string, payload.id, payload.patch),
  onSuccess: () => void invalidate(),
  onError: (error: Error) => toast.error(error.message),
});

const deleteMutation = useMutation({
  mutationFn: (id: string) => deletePortalBlock(auth.token as string, id),
  onSuccess: () => {
    toast.success("Blok usunięty");
    void invalidate();
  },
  onError: (error: Error) => toast.error(error.message),
});

function toggleActive(block: PortalBlock): void {
  updateMutation.mutate({ id: block.id, patch: { isActive: !block.isActive } });
}

function move(block: PortalBlock, delta: number): void {
  updateMutation.mutate({ id: block.id, patch: { sortOrder: Math.max(0, block.sortOrder + delta) } });
}
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-black">Sekcje portalu</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        Bloki widoczne w kolumnach bocznych strony głównej: linki, widgety i banery.
      </p>
    </div>

    <section class="space-y-3 rounded-2xl border bg-card p-4 shadow-sm">
      <h2 class="font-bold">Nowy blok</h2>
      <div class="grid gap-3 md:grid-cols-5">
        <select v-model="draft.type" class="h-10 rounded-md border border-input bg-background px-3 text-sm">
          <option v-for="option in BLOCK_TYPES" :key="option.value" :value="option.value">{{ option.label }}</option>
        </select>
        <select v-model="draft.position" class="h-10 rounded-md border border-input bg-background px-3 text-sm">
          <option v-for="option in POSITIONS" :key="option.value" :value="option.value">{{ option.label }}</option>
        </select>
        <AppInput v-model="draft.label" placeholder="Etykieta" data-testid="portal-block-label" />
        <AppInput v-model="draft.href" placeholder="Link (opcjonalnie)" />
        <AppButton :disabled="createMutation.isPending.value || !draft.label" @click="createMutation.mutate()">
          <Plus class="h-4 w-4" /> Dodaj
        </AppButton>
      </div>
    </section>

    <p v-if="blocksQuery.isLoading.value" class="text-sm text-muted-foreground">Ładowanie…</p>
    <p v-else-if="!blocks.length" class="rounded-2xl border border-dashed p-8 text-center text-sm text-muted-foreground">
      Brak bloków portalu.
    </p>

    <div v-else class="space-y-2">
      <article
        v-for="block in blocks"
        :key="block.id"
        class="flex flex-wrap items-center justify-between gap-3 rounded-xl border bg-card p-3"
      >
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <span class="rounded-md bg-muted px-2 py-0.5 text-[11px] font-bold uppercase">{{ block.type }}</span>
            <span class="text-[11px] text-muted-foreground">{{ block.position }}</span>
          </div>
          <div class="mt-1 font-semibold">{{ block.label }}</div>
          <div v-if="block.href" class="truncate text-xs text-muted-foreground">{{ block.href }}</div>
        </div>
        <div class="flex items-center gap-2">
          <AppButton size="sm" variant="ghost" @click="move(block, -1)">↑</AppButton>
          <AppButton size="sm" variant="ghost" @click="move(block, 1)">↓</AppButton>
          <AppButton size="sm" variant="outline" @click="toggleActive(block)">
            {{ block.isActive ? "Aktywny" : "Nieaktywny" }}
          </AppButton>
          <AppButton size="sm" variant="destructive" @click="deleteMutation.mutate(block.id)">
            <Trash2 class="h-3.5 w-3.5" />
          </AppButton>
        </div>
      </article>
    </div>
  </div>
</template>
