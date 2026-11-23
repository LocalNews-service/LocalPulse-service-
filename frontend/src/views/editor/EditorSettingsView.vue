<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import AppButton from "@/components/ui/AppButton.vue";
import { fetchCategories } from "@/api/posts.api";
import { fetchEditorSettings, updateEditorSettings } from "@/api/editor.api";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const auth = useAuthStore();
const toast = useToastStore();
const queryClient = useQueryClient();
const token = computed(() => auth.token as string);

const form = ref({
  displayName: "",
  notifyOnSubmission: true,
  defaultCategoryId: "",
  emailSignature: "",
});

const { data: settings } = useQuery({
  queryKey: ["editor-settings"],
  queryFn: () => fetchEditorSettings(token.value),
  enabled: computed(() => Boolean(token.value)),
});

const { data: categories } = useQuery({ queryKey: ["categories"], queryFn: fetchCategories });

watch(settings, (value) => {
  if (!value) return;
  form.value = {
    displayName: value.displayName ?? "",
    notifyOnSubmission: value.notifyOnSubmission,
    defaultCategoryId: value.defaultCategoryId ?? "",
    emailSignature: value.emailSignature ?? "",
  };
});

const save = useMutation({
  mutationFn: () => updateEditorSettings(token.value, form.value),
  onSuccess: () => {
    void queryClient.invalidateQueries({ queryKey: ["editor-settings"] });
    toast.success("Ustawienia zapisane.");
  },
  onError: (error: Error) => toast.error(error.message),
});

const inputClass =
  "h-10 w-full rounded-md border border-input bg-background px-3 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring";
</script>

<template>
  <div class="max-w-xl space-y-6">
    <h1 class="text-3xl font-black">Ustawienia redaktora</h1>

    <form class="space-y-4" @submit.prevent="save.mutate()">
      <div class="space-y-2">
        <label for="displayName" class="text-sm font-medium">Wyświetlana nazwa</label>
        <input id="displayName" v-model="form.displayName" :class="inputClass" />
      </div>

      <div class="space-y-2">
        <label for="defaultCategoryId" class="text-sm font-medium">Domyślna kategoria postów</label>
        <select id="defaultCategoryId" v-model="form.defaultCategoryId" :class="inputClass">
          <option value="">— wybierz —</option>
          <option
            v-for="category in (categories ?? []).filter((entry) => entry.id !== 'all')"
            :key="category.id"
            :value="category.id"
          >
            {{ category.label }}
          </option>
        </select>
      </div>

      <label class="flex items-center gap-2 text-sm">
        <input v-model="form.notifyOnSubmission" type="checkbox" />
        Powiadamiaj o nowych zgłoszeniach
      </label>

      <div class="space-y-2">
        <label for="emailSignature" class="text-sm font-medium">Podpis w wiadomościach</label>
        <textarea id="emailSignature" v-model="form.emailSignature" rows="4" :class="`${inputClass} h-auto py-2`" />
      </div>

      <AppButton type="submit" :disabled="save.isPending.value">
        {{ save.isPending.value ? "Zapisywanie…" : "Zapisz ustawienia" }}
      </AppButton>
    </form>
  </div>
</template>
