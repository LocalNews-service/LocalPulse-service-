<script setup lang="ts">
import { computed } from "vue";
import { useAuthStore } from "@/stores/auth";
import pl from "@/i18n/pl";

const auth = useAuthStore();
const roleLabel = computed(() => (auth.user?.role === "editor" ? "Redaktor" : "Użytkownik"));
</script>

<template>
  <div class="max-w-lg space-y-8">
    <div>
      <h1 class="text-3xl font-black">Moje konto</h1>
      <p class="mt-2 text-muted-foreground">Dane logowania i kontaktowe powiązane z zgłoszeniami.</p>
    </div>

    <div class="space-y-4 rounded-xl bg-white p-6 text-sm shadow-sm">
      <div>
        <p class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Imię i nazwisko</p>
        <p class="text-lg font-semibold">{{ auth.user?.name ?? "—" }}</p>
      </div>
      <div>
        <p class="text-xs font-bold uppercase tracking-wide text-muted-foreground">E-mail</p>
        <p class="font-semibold">{{ auth.user?.email ?? "—" }}</p>
      </div>
      <div>
        <p class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Rola</p>
        <p class="font-semibold">{{ roleLabel }}</p>
      </div>
    </div>

    <p class="text-xs text-muted-foreground">
      Zmiana hasła i danych profilu — wkrótce. W razie pytań: redakcja@112bilgoraj.pl
    </p>
    <p class="text-sm">{{ pl.cms.logout }} — przycisk w menu bocznym.</p>
  </div>
</template>
