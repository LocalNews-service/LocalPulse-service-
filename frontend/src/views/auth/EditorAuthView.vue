<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ArrowRight, KeyRound, Lock, Mail, Newspaper, User } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import { ApiError } from "@/api/client";
import { useSeo } from "@/composables/useSeo";
import { getPostLoginPath, isSafeRedirect } from "@/lib/auth-redirects";
import { applicationUrl } from "@/lib/routes";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const route = useRoute();
const router = useRouter();
const auth = useAuthStore();
const toast = useToastStore();

const isRegister = computed(() => route.path === "/red/rejestracja");
const redirect = computed(() => {
  const value = route.query.redirect;
  return typeof value === "string" && isSafeRedirect(value) ? value : undefined;
});

useSeo({
  title: isRegister.value ? "Rejestracja redakcji" : "Logowanie redakcji",
  description: "Osobne wejście dla redaktorów Panoramy Kraju: panel treści, moderacja i agregator.",
  url: route.fullPath,
});

const form = ref({
  name: "",
  email: "",
  password: "",
  confirmPassword: "",
  editorKey: "",
  acceptTerms: false,
});

const errors = ref<Record<string, string>>({});
const isSubmitting = ref(false);

const switchHref = computed(() =>
  applicationUrl(isRegister.value ? "/red" : "/red/rejestracja", redirect.value ? { redirect: redirect.value } : {}),
);

const title = computed(() => (isRegister.value ? "Konto redaktora" : "Panel redakcji"));
const subtitle = computed(() =>
  isRegister.value
    ? "Konto zakłada się kluczem redakcji od administratora portalu."
    : "Osobne wejście dla zespołu — po zalogowaniu przechodzisz prosto do panelu.",
);

function validate(): boolean {
  const next: Record<string, string> = {};
  if (isRegister.value && form.value.name.trim().length < 2) {
    next.name = "Podaj imię (min. 2 znaki).";
  }
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.value.email)) next.email = "Podaj poprawny adres e-mail.";
  const passwordIssue = passwordProblem(form.value.password, isRegister.value);
  if (passwordIssue) next.password = passwordIssue;
  if (isRegister.value && form.value.password !== form.value.confirmPassword) {
    next.confirmPassword = "Hasła nie są identyczne.";
  }
  if (isRegister.value && form.value.editorKey.trim() === "") {
    next.editorKey = "Podaj klucz redakcji.";
  }
  if (isRegister.value && !form.value.acceptTerms) next.acceptTerms = "Zaakceptuj regulamin i politykę prywatności.";
  errors.value = next;
  return Object.keys(next).length === 0;
}

function passwordProblem(password: string, strong: boolean): string | null {
  if (password.length < 8) return "Hasło musi mieć minimum 8 znaków.";
  if (!strong) return null;
  if (password.length < 12) return "Hasło musi mieć minimum 12 znaków.";
  if (!/[A-Z]/.test(password)) return "Hasło musi zawierać wielką literę.";
  if (!/[a-z]/.test(password)) return "Hasło musi zawierać małą literę.";
  if (!/[0-9]/.test(password)) return "Hasło musi zawierać cyfrę.";
  if (!/[^A-Za-z0-9]/.test(password)) return "Hasło musi zawierać znak specjalny.";
  return null;
}

async function onSubmit(): Promise<void> {
  if (isSubmitting.value || !validate()) return;

  isSubmitting.value = true;
  try {
    if (isRegister.value) {
      await auth.register({
        name: form.value.name.trim(),
        email: form.value.email.trim(),
        password: form.value.password,
        confirmPassword: form.value.confirmPassword,
        acceptTerms: form.value.acceptTerms,
        role: "editor",
        editorKey: form.value.editorKey.trim(),
      });
      toast.success("Konto redaktora utworzone");
    } else {
      await auth.login(form.value.email.trim(), form.value.password, "editor");
      toast.success("Zalogowano do panelu");
    }
    await router.replace(getPostLoginPath("editor", redirect.value));
  } catch (error) {
    const message =
      error instanceof ApiError
        ? error.details?.[0]?.message ?? error.message
        : error instanceof Error
          ? error.message
          : "Nie udało się zalogować.";
    toast.error(message);
  } finally {
    isSubmitting.value = false;
  }
}
</script>

<template>
  <div class="container flex min-h-[70vh] items-center justify-center py-12">
    <div class="w-full max-w-md space-y-6 rounded-3xl border bg-card p-8 shadow-xl">
      <div class="space-y-2 text-center">
        <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-primary/10 text-primary">
          <Newspaper class="h-6 w-6" />
        </div>
        <h1 class="text-2xl font-black">{{ title }}</h1>
        <p class="text-sm text-muted-foreground">{{ subtitle }}</p>
      </div>

      <form class="space-y-4" novalidate @submit.prevent="onSubmit">
        <div v-if="isRegister">
          <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Imię i nazwisko</label>
          <div class="relative">
            <User class="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
            <AppInput v-model="form.name" class="pl-9" placeholder="Jan Kowalski" data-testid="editor-register-name" />
          </div>
          <p v-if="errors.name" class="mt-1 text-xs font-bold text-destructive">{{ errors.name }}</p>
        </div>

        <div>
          <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Służbowy e-mail</label>
          <div class="relative">
            <Mail class="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
            <AppInput
              v-model="form.email"
              class="pl-9"
              type="email"
              autocomplete="email"
              placeholder="jan@panoramakraju.pl"
              data-testid="editor-auth-email"
            />
          </div>
          <p v-if="errors.email" class="mt-1 text-xs font-bold text-destructive">{{ errors.email }}</p>
        </div>

        <div>
          <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Hasło</label>
          <div class="relative">
            <Lock class="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
            <AppInput
              v-model="form.password"
              class="pl-9"
              type="password"
              :autocomplete="isRegister ? 'new-password' : 'current-password'"
              placeholder="••••••••"
              data-testid="editor-auth-password"
            />
          </div>
          <p v-if="errors.password" class="mt-1 text-xs font-bold text-destructive">{{ errors.password }}</p>
        </div>

        <div v-if="isRegister">
          <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Powtórz hasło</label>
          <div class="relative">
            <Lock class="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
            <AppInput v-model="form.confirmPassword" class="pl-9" type="password" autocomplete="new-password" />
          </div>
          <p v-if="errors.confirmPassword" class="mt-1 text-xs font-bold text-destructive">
            {{ errors.confirmPassword }}
          </p>
        </div>

        <div v-if="isRegister">
          <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Klucz redakcji</label>
          <div class="relative">
            <KeyRound class="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
            <AppInput
              v-model="form.editorKey"
              class="pl-9"
              type="password"
              autocomplete="off"
              placeholder="od administratora portalu"
              data-testid="editor-auth-key"
            />
          </div>
          <p v-if="errors.editorKey" class="mt-1 text-xs font-bold text-destructive">{{ errors.editorKey }}</p>
        </div>

        <div v-if="isRegister">
          <label class="flex items-start gap-2 text-sm">
            <input v-model="form.acceptTerms" type="checkbox" class="mt-0.5 h-4 w-4 rounded border-input" />
            <span>
              Akceptuję
              <RouterLink to="/regulamin" class="font-semibold text-primary">regulamin</RouterLink>
              i
              <RouterLink to="/polityka-prywatnosci" class="font-semibold text-primary">politykę prywatności</RouterLink>.
            </span>
          </label>
          <p v-if="errors.acceptTerms" class="mt-1 text-xs font-bold text-destructive">{{ errors.acceptTerms }}</p>
        </div>

        <AppButton type="submit" block :disabled="isSubmitting" data-testid="editor-auth-submit">
          {{ isSubmitting ? "Przetwarzanie…" : isRegister ? "Utwórz konto redaktora" : "Zaloguj się do panelu" }}
          <ArrowRight v-if="!isSubmitting" class="h-4 w-4" />
        </AppButton>
      </form>

      <div class="space-y-3 text-center text-sm">
        <RouterLink :to="switchHref" class="font-semibold text-primary hover:underline">
          {{ isRegister ? "Mam już konto redaktora" : "Pierwsze wejście — utwórz konto redaktora" }}
        </RouterLink>
        <p class="text-xs text-muted-foreground">
          Szukasz konta dla czytelnika?
          <RouterLink to="/login" class="font-semibold text-primary hover:underline">Zaloguj się tutaj</RouterLink>.
        </p>
      </div>
    </div>
  </div>
</template>
