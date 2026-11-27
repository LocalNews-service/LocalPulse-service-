<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { FileText } from "lucide-vue-next";
import CmsSidebar from "@/components/cms/CmsSidebar.vue";
import { editorModules } from "@/composables/useCmsModules";
import { fetchEditorOverview } from "@/api/editor.api";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();
const token = computed(() => auth.token as string);

const { data: overview } = useQuery({
  queryKey: ["editor-overview"],
  queryFn: () => fetchEditorOverview(token.value),
  enabled: computed(() => Boolean(token.value)),
  refetchInterval: 60_000,
});

const badges = computed(() => ({
  pending: overview.value?.pending ?? 0,
  classifiedsPending: (overview.value as { classifiedsPending?: number } | undefined)?.classifiedsPending ?? 0,
  businessPending: (overview.value as { businessPending?: number } | undefined)?.businessPending ?? 0,
  aggregated: (overview.value as { aggregatedPending?: number } | undefined)?.aggregatedPending ?? 0,
}));
</script>

<template>
  <div class="cms-panel min-h-screen">
    <div class="mx-auto flex min-h-screen max-w-[1600px] flex-col lg:flex-row">
      <CmsSidebar
        :modules="editorModules"
        base-path="/editor"
        :brand="{ title: 'Panorama', subtitle: 'Kraju', icon: FileText }"
        :badges="badges"
        logout-redirect="/red"
      />
      <main class="flex-1 px-4 py-8 md:px-10">
        <p class="mb-4 text-xs font-semibold uppercase tracking-widest text-muted-foreground">Panel redaktora</p>
        <RouterView />
      </main>
    </div>
  </div>
</template>
