<script setup lang="ts">
import { computed, onMounted } from "vue";
import { usePush } from "@/composables/usePush";
import { useAuthStore } from "@/stores/auth";

const props = withDefaults(defineProps<{ lat?: number | null; lng?: number | null; radiusKm?: number }>(), {
  lat: null,
  lng: null,
  radiusKm: 15,
});

const auth = useAuthStore();
const push = usePush();

const label = computed(() => {
  switch (push.state.value) {
    case "granted":
      return "Powiadomienia włączone";
    case "denied":
      return "Powiadomienia zablokowane w przeglądarce";
    case "unsupported":
      return "Ta przeglądarka nie wspiera powiadomień";
    case "busy":
      return "Włączanie…";
    default:
      return "Powiadom mnie o zdarzeniach w pobliżu";
  }
});

async function toggle(): Promise<void> {
  if (push.state.value === "granted") {
    await push.disable(auth.token ?? "");
    return;
  }

  const area =
    typeof props.lat === "number" && typeof props.lng === "number"
      ? { lat: props.lat, lng: props.lng, radiusKm: props.radiusKm }
      : undefined;
  await push.enable(auth.token ?? "", area);
}

onMounted(() => {
  void push.register();
});
</script>

<template>
  <div class="rounded-xl border border-slate-200 p-4 dark:border-slate-700">
    <p class="text-sm font-semibold text-slate-900 dark:text-slate-100">Powiadomienia push</p>
    <p class="mt-1 text-sm text-slate-600 dark:text-slate-300">
      Wyślemy sygnał, gdy coś ważnego wydarzy się w Twojej okolicy. Możesz wyłączyć je w każdej chwili.
    </p>
    <p v-if="push.error.value" class="mt-2 text-sm text-rose-600">{{ push.error.value }}</p>
    <button
      type="button"
      class="mt-3 rounded-lg bg-sky-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-sky-700 disabled:cursor-not-allowed disabled:opacity-60"
      :disabled="!auth.isAuthenticated || push.state.value === 'unsupported' || push.state.value === 'busy'"
      @click="toggle"
    >
      {{ label }}
    </button>
    <p v-if="!auth.isAuthenticated" class="mt-2 text-xs text-slate-500">
      Zaloguj się, aby zapisać ustawienie powiadomień na swoim koncie.
    </p>
  </div>
</template>
