<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import AppButton from "@/components/ui/AppButton.vue";
import { useAuthStore } from "@/stores/auth";
import pl from "@/i18n/pl";

const route = useRoute();
const auth = useAuthStore();

const isEditorArea = computed(() => route.path.startsWith("/editor"));
const panelLabel = computed(() => (isEditorArea.value ? pl.cms.editorPanelLabel : pl.cms.panelLabel));
</script>

<template>
  <div class="min-h-screen bg-slate-50">
    <header class="border-b bg-white">
      <div class="mx-auto flex h-14 max-w-6xl items-center justify-between px-4">
        <RouterLink to="/" class="text-lg font-black tracking-tight">
          {{ pl.branding.logoPrefix }}<span class="text-primary">{{ pl.branding.logoSuffix }}</span>
        </RouterLink>
        <div class="flex items-center gap-3 text-sm">
          <span class="text-muted-foreground">{{ auth.user?.email }}</span>
          <AppButton to="/" variant="outline" size="sm">Strona publiczna</AppButton>
        </div>
      </div>
    </header>

    <main class="mx-auto max-w-6xl px-4 py-10">
      <h1 class="text-2xl font-black">{{ panelLabel }}</h1>
      <p class="mt-2 text-sm text-muted-foreground">
        Moduł <code class="rounded bg-slate-200 px-1">{{ route.path }}</code> jest w trakcie migracji do Vue.
      </p>
      <div class="mt-6 rounded-xl border border-dashed bg-white p-8 text-sm text-muted-foreground">
        Warstwa danych (Go), uwierzytelnianie i publiczna część serwisu są gotowe. Panel redakcyjny
        zostanie podłączony w kolejnym kroku.
      </div>
    </main>
  </div>
</template>
