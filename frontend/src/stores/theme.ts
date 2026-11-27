import { computed, ref } from "vue";
import { defineStore } from "pinia";
import {
  applyTheme,
  readStoredTheme,
  resolveTheme,
  systemPrefersDark,
  watchSystemTheme,
  writeStoredTheme,
  type ResolvedTheme,
  type ThemePreference,
} from "@/lib/theme";

export const useThemeStore = defineStore("theme", () => {
  const preference = ref<ThemePreference>("system");
  const systemDark = ref(false);
  let stopWatching: (() => void) | undefined;

  const resolved = computed<ResolvedTheme>(() => resolveTheme(preference.value, systemDark.value));
  const isDark = computed(() => resolved.value === "dark");

  function apply(): void {
    applyTheme(resolved.value);
  }

  function set(next: ThemePreference): void {
    preference.value = next;
    writeStoredTheme(next);
    apply();
  }

  function toggle(): void {
    set(resolved.value === "dark" ? "light" : "dark");
  }

  /** Reads the stored preference and follows the system one until the page is closed. */
  function init(): void {
    preference.value = readStoredTheme();
    systemDark.value = systemPrefersDark();
    apply();

    stopWatching?.();
    stopWatching = watchSystemTheme((prefersDark) => {
      systemDark.value = prefersDark;
      if (preference.value === "system") apply();
    });
  }

  return { preference, resolved, isDark, init, set, toggle };
});
