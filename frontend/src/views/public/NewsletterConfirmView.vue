<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { CheckCircle2, Loader2, XCircle } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { API_BASE_URL } from "@/lib/config";

type State = "loading" | "confirmed" | "unsubscribed" | "error";

const route = useRoute();
const state = ref<State>("loading");

const action = computed(() => (route.path.endsWith("wypisz") ? "unsubscribe" : "confirm"));

onMounted(async () => {
  const token = typeof route.query.token === "string" ? route.query.token : "";
  if (!token) {
    state.value = "error";
    return;
  }

  try {
    const response = await fetch(
      `${API_BASE_URL}/newsletter/${action.value}?token=${encodeURIComponent(token)}`,
      { headers: { Accept: "application/json" }, credentials: "include" },
    );
    if (!response.ok) throw new Error(String(response.status));
    state.value = action.value === "unsubscribe" ? "unsubscribed" : "confirmed";
  } catch {
    state.value = "error";
  }
});
</script>

<template>
  <div class="container mx-auto max-w-xl px-4 py-16">
    <div class="rounded-3xl border bg-card p-8 text-center shadow-sm">
      <template v-if="state === 'loading'">
        <Loader2 class="mx-auto h-10 w-10 animate-spin text-primary" aria-hidden="true" />
        <h1 class="mt-4 text-2xl font-black">Potwierdzamy…</h1>
        <p class="mt-2 text-muted-foreground">Chwila, sprawdzamy Twój link.</p>
      </template>

      <template v-else-if="state === 'confirmed'">
        <CheckCircle2 class="mx-auto h-10 w-10 text-emerald-600" aria-hidden="true" />
        <h1 class="mt-4 text-2xl font-black">Zapis potwierdzony</h1>
        <p class="mt-2 text-muted-foreground">
          Jesteś na liście newslettera Panoramy Kraju. Wiadomości przyjdą rano, od poniedziałku do piątku.
        </p>
        <AppButton to="/" class="mt-6">Wróć na stronę główną</AppButton>
      </template>

      <template v-else-if="state === 'unsubscribed'">
        <CheckCircle2 class="mx-auto h-10 w-10 text-muted-foreground" aria-hidden="true" />
        <h1 class="mt-4 text-2xl font-black">Wypisano z newslettera</h1>
        <p class="mt-2 text-muted-foreground">Nie będziemy już wysyłać wiadomości. Możesz zapisać się ponownie w każdej chwili.</p>
        <AppButton to="/" class="mt-6">Wróć na stronę główną</AppButton>
      </template>

      <template v-else>
        <XCircle class="mx-auto h-10 w-10 text-alert" aria-hidden="true" />
        <h1 class="mt-4 text-2xl font-black">Link jest nieprawidłowy</h1>
        <p class="mt-2 text-muted-foreground">Link mógł wygasnąć albo został już użyty. Zapisz się ponownie w stopce strony.</p>
        <AppButton to="/" class="mt-6">Wróć na stronę główną</AppButton>
      </template>
    </div>
  </div>
</template>
