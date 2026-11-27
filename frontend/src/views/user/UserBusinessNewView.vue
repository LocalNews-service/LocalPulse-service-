<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import AppButton from "@/components/ui/AppButton.vue";
import { createBusiness } from "@/api/business.api";
import { businessSchema } from "@/lib/validation";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const CATEGORIES = ["Gastronomia", "Budowlanka", "Medycyna", "Handel", "Usługi", "Inne"];

const router = useRouter();
const auth = useAuthStore();
const toast = useToastStore();

const form = ref({
  name: "",
  category: CATEGORIES[0],
  description: "",
  address: "",
  phone: "",
  email: "",
  website: "",
});
const errors = ref<Record<string, string>>({});
const isSubmitting = ref(false);

async function onSubmit(): Promise<void> {
  const result = businessSchema.safeParse(form.value);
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
    await createBusiness(auth.token as string, {
      ...form.value,
      phone: form.value.phone || undefined,
      email: form.value.email || undefined,
      website: form.value.website || undefined,
    });
    toast.push({ title: "Firma wysłana do moderacji.", variant: "success" });
    await router.push("/user/business");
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
    <h1 class="text-3xl font-black">Dodaj firmę do katalogu</h1>
    <form class="space-y-4" novalidate @submit.prevent="onSubmit">
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Nazwa firmy</label>
        <input v-model="form.name" :class="inputClass" data-testid="business-name" />
        <p v-if="errors.name" class="text-xs font-bold text-destructive">{{ errors.name }}</p>
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Branża</label>
        <select v-model="form.category" :class="inputClass">
          <option v-for="category in CATEGORIES" :key="category" :value="category">{{ category }}</option>
        </select>
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Opis</label>
        <textarea v-model="form.description" rows="5" :class="`${inputClass} h-auto py-3`" data-testid="business-description" />
        <p v-if="errors.description" class="text-xs font-bold text-destructive">{{ errors.description }}</p>
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Adres</label>
        <input v-model="form.address" :class="inputClass" />
        <p v-if="errors.address" class="text-xs font-bold text-destructive">{{ errors.address }}</p>
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Telefon</label>
        <input v-model="form.phone" :class="inputClass" />
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">E-mail</label>
        <input v-model="form.email" type="email" :class="inputClass" />
      </div>
      <div>
        <label class="text-xs font-bold uppercase tracking-wide text-muted-foreground">Strona WWW</label>
        <input v-model="form.website" :class="inputClass" placeholder="https://..." />
      </div>
      <AppButton type="submit" :disabled="isSubmitting" data-testid="business-submit">
        {{ isSubmitting ? "Wysyłanie…" : "Wyślij do moderacji" }}
      </AppButton>
    </form>
  </div>
</template>
