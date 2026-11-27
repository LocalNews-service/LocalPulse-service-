<script setup lang="ts">
import { computed, ref } from "vue";
import { cn } from "@/lib/utils";
import AppButton from "@/components/ui/AppButton.vue";
import { markDirty } from "@/lib/unsaved";

export type FieldKind = "text" | "email" | "number" | "tel" | "textarea" | "select";

export interface FormFieldDef {
  name: string;
  label: string;
  kind?: FieldKind;
  placeholder?: string;
  hint?: string;
  required?: boolean;
  min?: number;
  max?: number;
  options?: { value: string; label: string }[];
}

const props = withDefaults(
  defineProps<{
    fields: FormFieldDef[];
    submitLabel?: string;
    draftLabel?: string;
    class?: string;
  }>(),
  { submitLabel: "Zapisz", draftLabel: "Szkic zapisany automatycznie", class: undefined },
);

const emit = defineEmits<{ submit: [values: Record<string, string>]; draft: [values: Record<string, string>] }>();

const values = ref<Record<string, string>>({});
const errors = ref<Record<string, string>>({});
const savedAt = ref<Date | null>(null);

const dirty = computed(() => Object.values(values.value).some((value) => value.trim() !== ""));
const canSubmit = computed(() => props.fields.every((field) => !field.required || (values.value[field.name] ?? "").trim() !== ""));

// validateOne explains what to do, not what went wrong.
function validateOne(field: FormFieldDef): string {
  const value = (values.value[field.name] ?? "").trim();
  if (!value) return field.required ? `Uzupełnij pole „${field.label}”.` : "";

  if (field.kind === "email" && !/^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(value)) {
    return "Podaj adres w formacie nazwa@domena.pl.";
  }
  if (field.kind === "number") {
    const number = Number(value);
    if (Number.isNaN(number)) return "Wpisz liczbę, np. 1200.";
    if (typeof field.min === "number" && number < field.min) return `Wpisz co najmniej ${field.min}.`;
    if (typeof field.max === "number" && number > field.max) return `Wpisz najwyżej ${field.max}.`;
  }
  if (field.required && value.length < 3) return `Pole „${field.label}” musi mieć co najmniej 3 znaki.`;
  return "";
}

function validateAll(): boolean {
  const next: Record<string, string> = {};
  for (const field of props.fields) {
    const message = validateOne(field);
    if (message) next[field.name] = message;
  }
  errors.value = next;
  return Object.keys(next).length === 0;
}

function onInput(name: string, value: string): void {
  values.value = { ...values.value, [name]: value };
  markDirty(true);
}

function reset(): void {
  values.value = {};
  errors.value = {};
  savedAt.value = null;
  markDirty(false);
}

function onBlur(field: FormFieldDef): void {
  const message = validateOne(field);
  errors.value = { ...errors.value, [field.name]: message };
}

function submit(): void {
  if (!validateAll()) {
    const first = props.fields.find((field) => errors.value[field.name]);
    if (first) document.getElementById(first.name)?.focus();
    return;
  }
  emit("submit", values.value);
}

function saveDraft(): void {
  emit("draft", values.value);
  savedAt.value = new Date();
}

defineExpose({ values, errors, validateAll, submit, saveDraft, reset });
</script>

<template>
  <form :class="cn('space-y-5', props.class)" novalidate @submit.prevent="submit">
    <div v-for="field in props.fields" :key="field.name" class="space-y-1.5">
      <label :for="field.name" class="block text-sm font-semibold">
        {{ field.label }}
        <span v-if="field.required" class="text-destructive" aria-hidden="true">*</span>
      </label>

      <textarea
        v-if="field.kind === 'textarea'"
        :id="field.name"
        :name="field.name"
        :value="values[field.name] ?? ''"
        :placeholder="field.placeholder"
        :aria-invalid="Boolean(errors[field.name])"
        :aria-describedby="errors[field.name] ? `${field.name}-error` : undefined"
        rows="4"
        class="w-full rounded-md border bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2"
        :class="errors[field.name] ? 'border-destructive focus-visible:ring-destructive' : 'border-input focus-visible:ring-ring'"
        @input="onInput(field.name, ($event.target as HTMLTextAreaElement).value)"
        @blur="onBlur(field)"
      />

      <select
        v-else-if="field.kind === 'select'"
        :id="field.name"
        :name="field.name"
        :value="values[field.name] ?? ''"
        :aria-invalid="Boolean(errors[field.name])"
        class="h-10 w-full rounded-md border bg-background px-3 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2"
        :class="errors[field.name] ? 'border-destructive focus-visible:ring-destructive' : 'border-input focus-visible:ring-ring'"
        @change="onInput(field.name, ($event.target as HTMLSelectElement).value); onBlur(field)"
        @blur="onBlur(field)"
      >
        <option value="">— wybierz —</option>
        <option v-for="option in field.options ?? []" :key="option.value" :value="option.value">
          {{ option.label }}
        </option>
      </select>

      <input
        v-else
        :id="field.name"
        :name="field.name"
        :type="field.kind ?? 'text'"
        :value="values[field.name] ?? ''"
        :placeholder="field.placeholder"
        :aria-invalid="Boolean(errors[field.name])"
        :aria-describedby="errors[field.name] ? `${field.name}-error` : undefined"
        class="h-10 w-full rounded-md border bg-background px-3 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2"
        :class="errors[field.name] ? 'border-destructive focus-visible:ring-destructive' : 'border-input focus-visible:ring-ring'"
        @input="onInput(field.name, ($event.target as HTMLInputElement).value)"
        @blur="onBlur(field)"
      />

      <p v-if="errors[field.name]" :id="`${field.name}-error`" class="text-sm font-medium text-destructive">
        {{ errors[field.name] }}
      </p>
      <p v-else-if="field.hint" class="text-xs text-muted-foreground">{{ field.hint }}</p>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-3 border-t pt-4">
      <p class="text-xs text-muted-foreground">
        <span v-if="savedAt">{{ props.draftLabel }}</span>
        <span v-else-if="dirty">Zmiany nie są jeszcze zapisane.</span>
      </p>
      <div class="flex gap-2">
        <AppButton type="button" variant="outline" :disabled="!dirty" @click="saveDraft">Zapisz szkic</AppButton>
        <AppButton type="submit" :disabled="!canSubmit">{{ props.submitLabel }}</AppButton>
      </div>
    </div>
  </form>
</template>
