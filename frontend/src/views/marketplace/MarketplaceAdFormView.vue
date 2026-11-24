<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useMutation, useQuery } from "@tanstack/vue-query";
import { ArrowLeft, ImagePlus, Loader2, X } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import AppSelect from "@/components/ui/AppSelect.vue";
import LocationPickerMap from "@/components/cms/LocationPickerMap.vue";
import {
  createMarketplaceAd,
  fetchMarketplaceAd,
  fetchMarketplaceCategories,
  updateMarketplaceAd,
} from "@/api/marketplace.api";
import type { MarketplaceAdInput } from "@/api/marketplace.api";
import { useSeo } from "@/composables/useSeo";
import {
  AD_IMAGE_LIMIT,
  AD_TAG_LIMIT,
  AD_TYPE_OPTIONS,
  CONDITION_OPTIONS,
  PROMOTION_PLANS,
  normalizeTags,
  parseTags,
  readImageFiles,
} from "@/lib/ads";
import { BILGORAJ_CENTER } from "@/lib/geo";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import type { MarketplaceAdStatus, MarketplaceAdType, MarketplaceCondition } from "@/types";

const route = useRoute();
const router = useRouter();
const auth = useAuthStore();
const toast = useToastStore();

const editingId = computed(() => (typeof route.params.id === "string" ? route.params.id : null));
const isEditing = computed(() => Boolean(editingId.value));

useSeo({
  title: isEditing.value ? "Edytuj ogłoszenie" : "Dodaj ogłoszenie",
  description: "Dodaj bezpłatne ogłoszenie lokalne: sprzedam, kupię lub grzecznościowe.",
  url: isEditing.value ? `/ads/${editingId.value}/edit` : "/ads/new",
});

const form = ref({
  title: "",
  description: "",
  price: "",
  isNegotiable: false,
  condition: "USED_GOOD" as MarketplaceCondition,
  city: "Biłgoraj",
  categoryId: "",
  subcategory: "",
  type: "SELL" as MarketplaceAdType,
  videoUrl: "",
  pickupPersonal: true,
  shippingAvailable: false,
  tagsInput: "",
  promotionPlan: "NONE" as string,
  status: "ACTIVE" as MarketplaceAdStatus,
  lat: BILGORAJ_CENTER[0] as number,
  lng: BILGORAJ_CENTER[1] as number,
});

const images = ref<string[]>([]);
const errors = ref<Record<string, string>>({});
const imageError = ref("");

const categoriesQuery = useQuery({
  queryKey: ["marketplace", "categories"],
  queryFn: fetchMarketplaceCategories,
  staleTime: 60_000,
});

const categoryOptions = computed(() => [
  { value: "", label: "Wybierz kategorię" },
  ...(categoriesQuery.data.value ?? []).map((category) => ({
    value: category.id,
    label: category.name,
  })),
]);

const typeOptions = AD_TYPE_OPTIONS.map((option) => ({ value: option.value, label: option.label }));
const conditionOptions = CONDITION_OPTIONS.map((option) => ({ value: option.value, label: option.label }));
const promotionOptions = PROMOTION_PLANS.map((plan) => ({
  value: plan.id,
  label: `${plan.title} — ${plan.price}`,
}));
const statusOptions = [
  { value: "ACTIVE", label: "Aktywne" },
  { value: "RESERVED", label: "Zarezerwowane" },
  { value: "SOLD", label: "Sprzedane" },
  { value: "HIDDEN", label: "Ukryte" },
];

const existingQuery = useQuery({
  queryKey: computed(() => ["marketplace", "ad-edit", editingId.value]),
  queryFn: () => fetchMarketplaceAd(editingId.value as string),
  enabled: computed(() => Boolean(editingId.value)),
});

watch(
  () => existingQuery.data.value?.data,
  (ad) => {
    if (!ad) return;
    form.value = {
      title: ad.title,
      description: ad.description,
      price: ad.price ? String(ad.price) : "",
      isNegotiable: ad.isNegotiable,
      condition: ad.condition,
      city: ad.city,
      categoryId: ad.categoryId,
      subcategory: ad.subcategory ?? "",
      type: ad.type,
      videoUrl: ad.videoUrl ?? "",
      pickupPersonal: ad.pickupPersonal,
      shippingAvailable: ad.shippingAvailable,
      tagsInput: (ad.tags ?? []).join(" "),
      promotionPlan: ad.promotionPlan ?? "NONE",
      status: ad.status,
      lat: ad.lat ?? BILGORAJ_CENTER[0],
      lng: ad.lng ?? BILGORAJ_CENTER[1],
    };
    images.value = (ad.images ?? []).map((image) => image.url);
  },
  { immediate: true },
);

const parsedTags = computed(() => parseTags(form.value.tagsInput));

const coordinates = computed(() => ({ lat: form.value.lat, lng: form.value.lng }));

const saveMutation = useMutation({
  mutationFn: async (payload: MarketplaceAdInput) => {
    const token = auth.token as string;
    if (isEditing.value) {
      return updateMarketplaceAd(token, editingId.value as string, payload);
    }
    return createMarketplaceAd(token, payload);
  },
  onSuccess: (ad) => {
    toast.success(isEditing.value ? "Ogłoszenie zaktualizowane" : "Ogłoszenie opublikowane");
    void router.push(`/ads/${ad.id}`);
  },
  onError: (error: Error) => toast.error(error.message),
});

function validate(): boolean {
  const next: Record<string, string> = {};
  if (form.value.title.trim().length < 5) next.title = "Tytuł musi mieć minimum 5 znaków.";
  if (form.value.description.trim().length < 20) next.description = "Opis musi mieć minimum 20 znaków.";
  if (!form.value.categoryId) next.categoryId = "Wybierz kategorię.";
  if (!form.value.city.trim()) next.city = "Podaj miejscowość.";
  errors.value = next;
  return Object.keys(next).length === 0;
}

async function onFiles(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement;
  if (!input.files?.length) return;
  imageError.value = "";
  try {
    const loaded = await readImageFiles(input.files);
    images.value = [...images.value, ...loaded].slice(0, AD_IMAGE_LIMIT);
  } catch (error) {
    imageError.value = error instanceof Error ? error.message : "Nie udało się dodać zdjęć.";
  } finally {
    input.value = "";
  }
}

function removeImage(index: number): void {
  images.value = images.value.filter((_, position) => position !== index);
}

function setCoordinates(coords: { lat: number; lng: number } | null): void {
  if (!coords) return;
  form.value.lat = coords.lat;
  form.value.lng = coords.lng;
}

function onSubmit(): void {
  if (!validate()) return;
  saveMutation.mutate({
    title: form.value.title.trim(),
    description: form.value.description.trim(),
    price: Number(form.value.price) || 0,
    isNegotiable: form.value.isNegotiable,
    condition: form.value.condition,
    city: form.value.city.trim(),
    lat: form.value.lat,
    lng: form.value.lng,
    categoryId: form.value.categoryId,
    subcategory: form.value.subcategory || undefined,
    type: form.value.type,
    videoUrl: form.value.videoUrl || undefined,
    pickupPersonal: form.value.pickupPersonal,
    shippingAvailable: form.value.shippingAvailable,
    tags: normalizeTags(parsedTags.value),
    images: images.value,
    promotionPlan: form.value.promotionPlan === "NONE" ? undefined : form.value.promotionPlan,
    isPromoted: form.value.promotionPlan !== "NONE",
    status: form.value.status,
  });
}
</script>

<template>
  <div class="container max-w-4xl py-8">
    <AppButton variant="ghost" size="sm" class="mb-4" to="/ads">
      <ArrowLeft class="h-4 w-4" /> Wróć do ogłoszeń
    </AppButton>

    <h1 class="text-3xl font-black md:text-4xl">
      {{ isEditing ? "Edytuj ogłoszenie" : "Dodaj ogłoszenie" }}
    </h1>
    <p class="mt-2 text-muted-foreground">
      Wypełnij dane oferty. Ogłoszenie trafia od razu do publicznego katalogu i może być moderowane.
    </p>

    <form class="mt-8 space-y-6" novalidate @submit.prevent="onSubmit">
      <section class="space-y-4 rounded-3xl border bg-card p-6 shadow-sm">
        <h2 class="text-lg font-black">Podstawowe informacje</h2>

        <div class="grid gap-4 md:grid-cols-2">
          <div class="md:col-span-2">
            <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Tytuł</label>
            <AppInput v-model="form.title" maxlength="120" placeholder="np. Rower górski Kross Level 3.0" data-testid="ad-title" />
            <p v-if="errors.title" class="mt-1 text-xs font-bold text-destructive">{{ errors.title }}</p>
          </div>

          <div>
            <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Rodzaj</label>
            <AppSelect v-model="form.type" :options="typeOptions" data-testid="ad-type" />
          </div>

          <div>
            <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Kategoria</label>
            <AppSelect v-model="form.categoryId" :options="categoryOptions" data-testid="ad-category" />
            <p v-if="errors.categoryId" class="mt-1 text-xs font-bold text-destructive">{{ errors.categoryId }}</p>
          </div>

          <div class="md:col-span-2">
            <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Opis</label>
            <textarea
              v-model="form.description"
              rows="7"
              class="w-full rounded-xl border border-input bg-background p-3 text-sm"
              placeholder="Opisz przedmiot, stan, powód sprzedaży…"
              data-testid="ad-description"
            />
            <p v-if="errors.description" class="mt-1 text-xs font-bold text-destructive">{{ errors.description }}</p>
          </div>
        </div>
      </section>

      <section class="space-y-4 rounded-3xl border bg-card p-6 shadow-sm">
        <h2 class="text-lg font-black">Cena i stan</h2>
        <div class="grid gap-4 md:grid-cols-3">
          <div>
            <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Cena (zł)</label>
            <AppInput v-model="form.price" type="number" min="0" placeholder="0" data-testid="ad-price" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Stan</label>
            <AppSelect v-model="form.condition" :options="conditionOptions" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Status</label>
            <AppSelect v-model="form.status" :options="statusOptions" />
          </div>
        </div>

        <label class="flex items-center gap-2 text-sm font-medium">
          <input v-model="form.isNegotiable" type="checkbox" class="h-4 w-4 rounded border-input" />
          Cena do negocjacji
        </label>

        <div class="flex flex-wrap gap-6">
          <label class="flex items-center gap-2 text-sm font-medium">
            <input v-model="form.pickupPersonal" type="checkbox" class="h-4 w-4 rounded border-input" />
            Odbiór osobisty
          </label>
          <label class="flex items-center gap-2 text-sm font-medium">
            <input v-model="form.shippingAvailable" type="checkbox" class="h-4 w-4 rounded border-input" />
            Możliwa wysyłka
          </label>
        </div>
      </section>

      <section class="space-y-4 rounded-3xl border bg-card p-6 shadow-sm">
        <h2 class="text-lg font-black">Lokalizacja</h2>
        <div class="grid gap-4 md:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Miejscowość</label>
            <AppInput v-model="form.city" placeholder="Biłgoraj" data-testid="ad-city" />
            <p v-if="errors.city" class="mt-1 text-xs font-bold text-destructive">{{ errors.city }}</p>
          </div>
          <div>
            <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Dzielnica / ulica (opcjonalnie)</label>
            <AppInput v-model="form.subcategory" placeholder="np. Centrum" />
          </div>
        </div>
        <LocationPickerMap :model-value="coordinates" @update:model-value="setCoordinates" />
      </section>

      <section class="space-y-4 rounded-3xl border bg-card p-6 shadow-sm">
        <h2 class="text-lg font-black">Zdjęcia ({{ images.length }}/{{ AD_IMAGE_LIMIT }})</h2>
        <div class="flex flex-wrap gap-3">
          <div
            v-for="(image, index) in images"
            :key="index"
            class="relative h-24 w-32 overflow-hidden rounded-xl border"
          >
            <img :src="image" alt="" class="h-full w-full object-cover" />
            <button
              type="button"
              class="absolute right-1 top-1 rounded-full bg-black/70 p-1 text-white"
              @click="removeImage(index)"
            >
              <X class="h-3 w-3" />
            </button>
          </div>
          <label
            v-if="images.length < AD_IMAGE_LIMIT"
            class="flex h-24 w-32 cursor-pointer flex-col items-center justify-center gap-1 rounded-xl border-2 border-dashed text-xs font-semibold text-muted-foreground"
          >
            <ImagePlus class="h-5 w-5" />
            Dodaj zdjęcie
            <input type="file" accept="image/*" multiple class="hidden" @change="onFiles" />
          </label>
        </div>
        <p v-if="imageError" class="text-xs font-bold text-destructive">{{ imageError }}</p>
      </section>

      <section class="space-y-4 rounded-3xl border bg-card p-6 shadow-sm">
        <h2 class="text-lg font-black">Tagi i wyróżnienie</h2>
        <div>
          <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">
            Tagi (maks. {{ AD_TAG_LIMIT }})
          </label>
          <AppInput v-model="form.tagsInput" placeholder="rower, górski, kross" data-testid="ad-tags" />
          <div class="mt-2 flex flex-wrap gap-2">
            <span v-for="tag in parsedTags" :key="tag" class="rounded-full bg-muted px-2.5 py-1 text-xs font-semibold">
              #{{ tag }}
            </span>
          </div>
        </div>

        <div>
          <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Wyróżnienie</label>
          <AppSelect v-model="form.promotionPlan" :options="promotionOptions" />
        </div>

        <div>
          <label class="mb-1 block text-xs font-bold uppercase tracking-wide text-muted-foreground">Wideo (opcjonalnie)</label>
          <AppInput v-model="form.videoUrl" placeholder="https://…" />
        </div>
      </section>

      <div class="flex flex-wrap items-center justify-end gap-3">
        <AppButton variant="outline" to="/ads">Anuluj</AppButton>
        <AppButton type="submit" :disabled="saveMutation.isPending.value" data-testid="ad-submit">
          <Loader2 v-if="saveMutation.isPending.value" class="h-4 w-4 animate-spin" />
          {{ isEditing ? "Zapisz zmiany" : "Opublikuj ogłoszenie" }}
        </AppButton>
      </div>
    </form>
  </div>
</template>
