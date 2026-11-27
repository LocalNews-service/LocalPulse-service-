<script setup lang="ts">
import { computed, ref } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { Bell, BellOff, Bookmark, Loader2, Trash2 } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import {
  createSavedSearch,
  deleteSavedSearch,
  fetchSavedSearches,
  updateSavedSearch,
} from "@/api/marketplace.api";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const props = defineProps<{ query: string; filtersLabel: string }>();

const auth = useAuthStore();
const toast = useToastStore();
const queryClient = useQueryClient();
const name = ref("");

const saved = useQuery({
  queryKey: ["saved-searches"],
  queryFn: () => fetchSavedSearches(auth.token ?? ""),
  enabled: computed(() => auth.isAuthenticated && Boolean(auth.token)),
});

const items = computed(() => saved.data.value ?? []);

const create = useMutation({
  mutationFn: () =>
    createSavedSearch(auth.token ?? "", {
      name: name.value.trim() || props.filtersLabel,
      query: props.query,
      notify: true,
    }),
  onSuccess: () => {
    name.value = "";
    toast.success("Wyszukiwanie zapisane — powiadomimy o nowych ofertach");
    void queryClient.invalidateQueries({ queryKey: ["saved-searches"] });
  },
  onError: (error: Error) => toast.error(error.message),
});

const toggle = useMutation({
  mutationFn: (item: { id: string; notify: boolean }) =>
    updateSavedSearch(auth.token ?? "", item.id, { notify: !item.notify }),
  onSuccess: () => queryClient.invalidateQueries({ queryKey: ["saved-searches"] }),
  onError: (error: Error) => toast.error(error.message),
});

const remove = useMutation({
  mutationFn: (id: string) => deleteSavedSearch(auth.token ?? "", id),
  onSuccess: () => queryClient.invalidateQueries({ queryKey: ["saved-searches"] }),
  onError: (error: Error) => toast.error(error.message),
});

function clearBadge(id: string): void {
  void updateSavedSearch(auth.token ?? "", id, { seen: true }).then(() =>
    queryClient.invalidateQueries({ queryKey: ["saved-searches"] }),
  );
}
</script>

<template>
  <section class="rounded-2xl border bg-card p-4 shadow-sm" aria-labelledby="saved-searches-heading">
    <h2 id="saved-searches-heading" class="flex items-center gap-2 text-sm font-black uppercase tracking-wide">
      <Bookmark class="h-4 w-4" aria-hidden="true" />
      Zapisane wyszukiwania
    </h2>

    <p v-if="!auth.isAuthenticated" class="mt-2 text-xs text-muted-foreground">
      <RouterLink to="/login" class="font-semibold text-primary hover:underline">Zaloguj się</RouterLink>,
      aby zapisać filtry i dostawać powiadomienia o nowych ofertach.
    </p>

    <template v-else>
      <form class="mt-3 flex gap-2" @submit.prevent="create.mutate()">
        <AppInput v-model="name" :placeholder="filtersLabel || 'Nazwa wyszukiwania'" aria-label="Nazwa wyszukiwania" />
        <AppButton type="submit" size="sm" :disabled="create.isPending.value" data-testid="saved-search-add">
          <Loader2 v-if="create.isPending.value" class="h-4 w-4 animate-spin" aria-hidden="true" />
          Zapisz
        </AppButton>
      </form>

      <p v-if="saved.isLoading.value" class="mt-3 text-xs text-muted-foreground">Ładuję…</p>
      <ul v-else-if="items.length" class="mt-3 space-y-2">
        <li
          v-for="item in items"
          :key="item.id"
          class="flex items-start justify-between gap-2 rounded-xl border px-3 py-2"
        >
          <div class="min-w-0">
            <p class="truncate text-sm font-bold">{{ item.name }}</p>
            <p class="truncate text-xs text-muted-foreground">{{ item.query || "wszystkie oferty" }}</p>
          </div>
          <div class="flex shrink-0 items-center gap-1">
            <button
              v-if="item.newCount > 0"
              type="button"
              class="rounded-full bg-primary px-2 py-0.5 text-xs font-bold text-primary-foreground"
              :title="`${item.newCount} nowych ofert`"
              @click="clearBadge(item.id)"
            >
              +{{ item.newCount }}
            </button>
            <button
              type="button"
              class="rounded-full p-1.5 hover:bg-muted"
              :aria-label="item.notify ? 'Wyłącz powiadomienia' : 'Włącz powiadomienia'"
              @click="toggle.mutate(item)"
            >
              <Bell v-if="item.notify" class="h-4 w-4 text-primary" aria-hidden="true" />
              <BellOff v-else class="h-4 w-4 text-muted-foreground" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="rounded-full p-1.5 hover:bg-muted"
              aria-label="Usuń wyszukiwanie"
              @click="remove.mutate(item.id)"
            >
              <Trash2 class="h-4 w-4 text-muted-foreground" aria-hidden="true" />
            </button>
          </div>
        </li>
      </ul>
      <p v-else class="mt-3 text-xs text-muted-foreground">Nie masz jeszcze zapisanych wyszukiwań.</p>
    </template>
  </section>
</template>
