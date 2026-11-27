<script setup lang="ts">
import { computed } from "vue";
import { Moon, Sun } from "lucide-vue-next";
import { useThemeStore } from "@/stores/theme";

const props = withDefaults(defineProps<{ variant?: "icon" | "full" }>(), { variant: "icon" });

const theme = useThemeStore();

const label = computed(() =>
  theme.isDark ? "Włącz tryb jasny" : "Włącz tryb ciemny",
);

function toggle(): void {
  theme.toggle();
}
</script>

<template>
  <button
    v-if="props.variant === 'icon'"
    type="button"
    class="inline-flex h-9 w-9 items-center justify-center rounded-xl border border-input bg-background text-foreground transition-colors hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
    :aria-label="label"
    :aria-pressed="theme.isDark"
    data-testid="theme-toggle"
    @click="toggle"
  >
    <Sun v-if="theme.isDark" class="h-4 w-4" aria-hidden="true" />
    <Moon v-else class="h-4 w-4" aria-hidden="true" />
  </button>

  <button
    v-else
    type="button"
    class="flex w-full items-center gap-2 rounded-xl px-3 py-2 text-sm font-medium transition-colors hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
    :aria-pressed="theme.isDark"
    data-testid="theme-toggle"
    @click="toggle"
  >
    <Sun v-if="theme.isDark" class="h-4 w-4" aria-hidden="true" />
    <Moon v-else class="h-4 w-4" aria-hidden="true" />
    {{ theme.isDark ? "Tryb jasny" : "Tryb ciemny" }}
  </button>
</template>
