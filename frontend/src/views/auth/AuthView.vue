<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ArrowRight, Lock, Mail, ShieldCheck, User } from "lucide-vue-next";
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

// /login and /register are the two addresses; ?mode=register keeps the older
// links working.
const isRegister = computed(
  () => route.path === "/register" || route.query.mode === "register",
);
// The panel has its own addresses (/red, /red/rejestracja). Old links that
// still carry ?editor=1 are sent there so nobody lands on the reader's form.
const isEditor = computed(() => route.query.editor === "1" || route.path.startsWith("/red"));
const redirect = computed(() => {
  const value = route.query.redirect;
  return typeof value === "string" && isSafeRedirect(value) ? value : undefined;
});

useSeo({
  title: isRegister.value ? "Rejestracja" : isEditor.value ? "Logowanie redakcji" : "Logowanie",
  description: "Zaloguj się do LocalPulse, aby dodawać ogłoszenia, obserwować oferty i wysyłać wiadomości.",
  url: route.fullPath,
});

const form = ref({
  name: "",
  email: "",
  password: "",
  confirmPassword: "",
  acceptTerms: false,
});

const errors = ref<Record<string, string>>({});
const isSubmitting = ref(false);

const title = computed(() => {
  if (isRegister.value) return "Utwórz konto";
  return isEditor.value ? "Panel redakcji" : "Witaj ponownie";
});

const subtitle = computed(() => {
  if (isRegister.value) return "Konto pozwala dodawać ogłoszenia, obserwować oferty i pisać do sprzedających.";
  return isEditor.value
    ? "Dostęp wyłącznie dla redakcji portalu."
    : "Zaloguj się, aby dodawać ogłoszenia i zarządzać swoimi ofertami.";
});

// Both forms live at their own address (/login and /register) and keep the
// editor flag and the return page, so switching never loses them.
const switchHref = computed(() =>
  applicationUrl(isRegister.value ? "/login" : "/register", queryFor()),
);

function queryFor(): Record<string, string> {
  const next: Record<string, string> = {};
  if (isEditor.value) next.editor = "1";
  if (redirect.value) next.redirect = redirect.value;
  return next;
}

const switchLabel = computed(() => (isRegister.value ? "Mam już konto" : "Nie mam konta — rejestracja"));

const editorEntryHref = computed(() =>
  applicationUrl(isRegister.value ? "/red/rejestracja" : "/red", redirect.value ? { redirect: redirect.value } : {}),
);

onMounted(() => {
  if (isEditor.value) {
    void router.replace(editorEntryHref.value);
  }
});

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
  if (isRegister.value && !form.value.acceptTerms) next.acceptTerms = "Zaakceptuj regulamin i politykę prywatności.";
  errors.value = next;
  return Object.keys(next).length === 0;
}

// The server requires 12 characters with upper case, lower case, a digit and a
// special character on registration; login only checks the length.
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

async function onLogin(): Promise<void> {
  await auth.login(form.value.email.trim(), form.value.password, isEditor.value ? "editor" : undefined);
  toast.success("Zalogowano");
  await router.replace(getPostLoginPath(auth.isEditor ? "editor" : "user", redirect.value));
}

async function onRegister(): Promise<void> {
  await auth.register({
    name: form.value.name.trim(),
    email: form.value.email.trim(),
    password: form.value.password,
    confirmPassword: form.value.confirmPassword,
    acceptTerms: form.value.acceptTerms,
  });
  toast.success("Konto utworzone");
  await router.replace(getPostLoginPath(auth.isEditor ? "editor" : "user", redirect.value));
}

async function onSubmit(): Promise<void> {
  if (isSubmitting.value || !validate()) return;

  isSubmitting.value = true;
  try {
    if (isRegister.value) await onRegister();
    else await onLogin();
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
          <ShieldCheck class="h-6 w-6" />
        </div>
        <h1 class="text-2xl font-black">{{ title }}</h1>
        <p class="text-sm text-muted-foreground">{{ subtitle }}</p>
      </div>

      <form class="space-y-4" novalidate @submit.prevent="onSubmit">
        <div v-if="isRegister">
          <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Imię i nazwisko</label>
          <div class="relative">
            <User class="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
            <AppInput v-model="form.name" class="pl-9" placeholder="Jan Kowalski" data-testid="register-name" />
          </div>
          <p v-if="errors.name" class="mt-1 text-xs font-bold text-destructive">{{ errors.name }}</p>
        </div>

        <div>
          <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">E-mail</label>
          <div class="relative">
            <Mail class="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
            <AppInput
              v-model="form.email"
              class="pl-9"
              type="email"
              autocomplete="email"
              placeholder="jan@example.com"
              data-testid="auth-email"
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
              data-testid="auth-password"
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

        <AppButton type="submit" block :disabled="isSubmitting" data-testid="auth-submit">
          {{ isSubmitting ? "Przetwarzanie…" : isRegister ? "Utwórz konto" : "Zaloguj się" }}
          <ArrowRight v-if="!isSubmitting" class="h-4 w-4" />
        </AppButton>
      </form>

      <div class="space-y-3 text-center text-sm">
        <RouterLink :to="switchHref" class="font-semibold text-primary hover:underline">
          {{ switchLabel }}
        </RouterLink>
        <p v-if="redirect" class="text-xs text-muted-foreground">
          Po zalogowaniu wrócisz do: <code class="rounded bg-muted px-1">{{ redirect }}</code>
        </p>
      </div>
    </div>
  </div>
</template>
