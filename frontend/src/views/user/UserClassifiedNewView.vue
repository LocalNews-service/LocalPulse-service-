<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import AppButton from "@/components/ui/AppButton.vue";
import { createClassified } from "@/api/classifieds.api";
import { classifiedSchema } from "@/lib/validation";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const CATEGORIES = ["Motoryzacja", "Nieruchomości", "Praca", "Usługi", "Dom i ogród", "Pozostałe"];

const router = useRouter();
const auth = useAuthStore();
const toast = useToastStore();

const form = ref({
  title: "",
  category: CATEGORIES[0],
  description: "",
  price: "",
  location: "Biłgoraj",
  contactPhone: "",
  contactEmail: "",
});
const errors = ref<Record<string, string>>({});
const isSubmitting = ref(false);

async function onSubmit(): Promise<void> {
  const result = classifiedSchema.safeParse(form.value);
  if (!result.success) {
    const next: Record<string, string> = {};
    for (const issue of result.error.issues) {
      const key = String(issue.path[0] ?? "form");
      if (!next[key]) next[key] = issue.message;
    }
    errors.value = next;
    return;
  }

  errors.value = {};
  try {
    isSubmitting.value = true;
    await createClassified(auth.token as string, {
      ...form.value,
      price: form.value.price || undefined,
      contactPhone: form.value.contactPhone || undefined,
      contactEmail: form.value.contactEmail || undefined,
    });
    toast.push({ title: "Ogłoszenie wysłane do moderacji.", variant: "success" });
    await router.push("/user/classifieds");
  } catch (error) {
    toast.push({
      title: error instanceof Error ? error.message : "Błąd zapisu",
      variant: "destructive",
    });
  } finally {
    isSubmitting.value = false;
  }
}

const inputClass =
  "h-11 w-full rounded-xl border border-border bg-muted/50 px-4 text-sm font-medium focus:bg-card focus:outline-none focus:ring-2 focus:ring-primary/30";
</script>

<template>
  <div class="max-w-xl space-y-8">
    <h1 class="text-3xl font-black">Dodaj ogłoszenie</h1>
    <form class="space-y-4" novalidate @submit.prevent="onSubmit">
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Tytuł</label>
        <input v-model="form.title" :class="inputClass" data-testid="classified-title" />
        <p v-if="errors.title" class="text-xs font-bold text-destructive">{{ errors.title }}</p>
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Kategoria</label>
        <select v-model="form.category" :class="inputClass">
          <option v-for="category in CATEGORIES" :key="category" :value="category">{{ category }}</option>
        </select>
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Opis</label>
        <textarea v-model="form.description" rows="6" :class="`${inputClass} h-auto py-3`" data-testid="classified-description" />
        <p v-if="errors.description" class="text-xs font-bold text-destructive">{{ errors.description }}</p>
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Cena (opcjonalnie)</label>
        <input v-model="form.price" :class="inputClass" placeholder="np. 500 zł" />
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Miejscowość</label>
        <input v-model="form.location" :class="inputClass" />
        <p v-if="errors.location" class="text-xs font-bold text-destructive">{{ errors.location }}</p>
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Telefon</label>
        <input v-model="form.contactPhone" :class="inputClass" />
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">E-mail</label>
        <input v-model="form.contactEmail" type="email" :class="inputClass" />
      </div>
      <AppButton type="submit" :disabled="isSubmitting" data-testid="classified-submit">
        {{ isSubmitting ? "Wysyłanie…" : "Wyślij do moderacji" }}
      </AppButton>
    </form>
  </div>
</template>
