<script setup lang="ts">
import { computed, ref } from "vue";
import { useMutation } from "@tanstack/vue-query";
import { CheckCircle2, Loader2, Mail } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import { subscribeNewsletter } from "@/api/newsletter.api";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const auth = useAuthStore();
const toast = useToastStore();

const email = ref(auth.user?.email ?? "");
const consent = ref(false);
const done = ref(false);

const submit = useMutation({
  mutationFn: () =>
    subscribeNewsletter({
      email: email.value.trim(),
      name: auth.user?.name,
      consent: consent.value,
      source: "stopka",
    }),
  onSuccess: () => {
    done.value = true;
  },
  onError: (error: Error) => toast.error(error.message),
});

const canSubmit = computed(() => email.value.includes("@") && consent.value);

function send(): void {
  if (!canSubmit.value) return;
  submit.mutate();
}
</script>

<template>
  <section
    class="rounded-3xl border border-white/10 bg-white/5 p-6"
    aria-labelledby="newsletter-heading"
    data-testid="newsletter-signup"
  >
    <div class="flex items-center gap-2 text-sm font-black uppercase tracking-wide text-white/80">
      <Mail class="h-4 w-4" aria-hidden="true" />
      Newsletter
    </div>
    <h2 id="newsletter-heading" class="mt-2 text-xl font-black text-white">
      Najważniejsze z Polski, raz dziennie
    </h2>

    <template v-if="!done">
      <p class="mt-2 text-sm text-white/70">
        Zapisz się, potwierdź adres jednym kliknięciem i wypisz się kiedy chcesz.
      </p>

      <form class="mt-4 space-y-3" @submit.prevent="send">
        <label class="sr-only" for="newsletter-email">Adres e-mail</label>
        <AppInput
          id="newsletter-email"
          v-model="email"
          type="email"
          required
          autocomplete="email"
          placeholder="twoj@adres.pl"
          data-testid="newsletter-email"
        />

        <label class="flex items-start gap-2 text-xs text-white/70">
          <input
            v-model="consent"
            type="checkbox"
            required
            class="mt-0.5 h-4 w-4 rounded border-white/30"
            data-testid="newsletter-consent"
          />
          <span>
            Zgadzam się na otrzymywanie newslettera Panoramy Kraju i akceptuję
            <RouterLink to="/polityka-prywatnosci" class="font-semibold text-white underline">
              politykę prywatności
            </RouterLink>.
          </span>
        </label>

        <AppButton
          type="submit"
          block
          class="rounded-2xl bg-white text-slate-950 hover:bg-white/90"
          :disabled="!canSubmit || submit.isPending.value"
          data-testid="newsletter-submit"
        >
          <Loader2 v-if="submit.isPending.value" class="h-4 w-4 animate-spin" aria-hidden="true" />
          Zapisz mnie
        </AppButton>
      </form>
    </template>

    <p
      v-else
      class="mt-4 flex items-start gap-2 rounded-2xl bg-emerald-500/15 p-3 text-sm text-emerald-50"
      role="status"
      data-testid="newsletter-done"
    >
      <CheckCircle2 class="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
      Sprawdź skrzynkę — wysłaliśmy wiadomość z linkiem potwierdzającym zapis.
    </p>
  </section>
</template>
