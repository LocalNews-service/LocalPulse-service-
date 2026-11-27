<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { ArrowLeft, ArrowRight, Check, Eye, Loader2, Trash2 } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import { createMarketplaceAd, fetchMarketplaceCategories } from "@/api/marketplace.api";
import { formatAdPrice } from "@/lib/ads";
import { useAdDraft } from "@/lib/ad-draft";
import LeaveGuard from "@/components/ui/LeaveGuard.vue";
import { useAuthStore } from "@/stores/auth";
import { markDirty } from "@/lib/unsaved";
import { useToastStore } from "@/stores/toast";

const STEPS = ["Kategoria", "Szczegóły", "Zdjęcia i cena", "Podgląd"] as const;

const router = useRouter();
const auth = useAuthStore();
const toast = useToastStore();
const queryClient = useQueryClient();

const { draft, restored, completeness, save, reset } = useAdDraft();
const preview = ref(false);

const categories = useQuery({
  queryKey: ["marketplace", "categories"],
  queryFn: fetchMarketplaceCategories,
  staleTime: 300_000,
});

const step = computed({
  get: () => draft.step,
  set: (value: number) => {
    draft.step = Math.min(Math.max(value, 0), STEPS.length - 1);
  },
});

const canContinue = computed(() => {
  if (draft.step === 0) return Boolean(draft.categoryId);
  if (draft.step === 1) return draft.title.trim().length >= 8 && draft.description.trim().length >= 20 && draft.city.trim().length > 0;
  if (draft.step === 2) return draft.contactPhone.trim().length >= 7;
  return true;
});

const priceLabel = computed(() => formatAdPrice(Number(draft.price.replace(",", ".")) || 0));

const publish = useMutation({
  mutationFn: () =>
    createMarketplaceAd(auth.token ?? "", {
      title: draft.title.trim(),
      description: draft.description.trim(),
      price: Number(draft.price.replace(",", ".")) || 0,
      isNegotiable: false,
      condition: "USED_GOOD",
      city: draft.city.trim(),
      categoryId: draft.categoryId,
      type: "SELL",
      pickupPersonal: true,
      shippingAvailable: false,
      tags: [],
      images: draft.images,
      status: "ACTIVE",
    }),
  onSuccess: (ad) => {
    reset();
    void queryClient.invalidateQueries({ queryKey: ["marketplace"] });
    toast.success("Ogłoszenie opublikowane");
    void router.push(`/ads/${ad.id}`);
  },
  onError: (error: Error) => toast.error(error.message),
});

function next(): void {
  if (!canContinue.value) return;
  save();
  markDirty(true);
  step.value += 1;
  window.scrollTo({ top: 0, behavior: "smooth" });
}

function back(): void {
  step.value -= 1;
}

function discard(): void {
  reset();
  markDirty(false);
  toast.info("Szkic usunięty");
}
</script>

<template>
  <div class="container max-w-3xl py-8">
    <LeaveGuard title="Opuścić dodawanie ogłoszenia?" />

    <header class="mb-6">
      <h1 class="text-3xl font-black">Dodaj ogłoszenie</h1>
      <p class="mt-2 text-sm text-muted-foreground">
        Cztery kroki, podgląd na końcu. Szkic zapisuje się sam w tej przeglądarce.
      </p>
    </header>

    <div
      v-if="restored"
      class="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-2xl bg-primary/10 px-4 py-3 text-sm"
      data-testid="draft-banner"
    >
      <span>Wróciliśmy do Twojego szkicu ({{ completeness }}% gotowe).</span>
      <button type="button" class="inline-flex items-center gap-1 font-semibold text-primary" @click="discard">
        <Trash2 class="h-4 w-4" aria-hidden="true" /> Zacznij od nowa
      </button>
    </div>

    <ol class="mb-6 flex items-center gap-2" aria-label="Kroki formularza">
      <li
        v-for="(label, index) in STEPS"
        :key="label"
        class="flex flex-1 items-center gap-2 text-xs font-bold"
        :class="index <= step ? 'text-primary' : 'text-muted-foreground'"
      >
        <span
          class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full border"
          :class="index <= step ? 'border-primary bg-primary text-primary-foreground' : ''"
        >
          <Check v-if="index < step" class="h-3.5 w-3.5" aria-hidden="true" />
          <template v-else>{{ index + 1 }}</template>
        </span>
        <span class="hidden sm:inline">{{ label }}</span>
      </li>
    </ol>

    <form class="space-y-5 rounded-3xl border bg-card p-6 shadow-sm" @submit.prevent="next">
      <fieldset v-if="step === 0" class="space-y-3">
        <legend class="text-lg font-black">Wybierz kategorię</legend>
        <div class="grid gap-2 sm:grid-cols-2">
          <label
            v-for="category in categories.data.value ?? []"
            :key="category.id"
            class="flex cursor-pointer items-center gap-2 rounded-2xl border px-4 py-3 text-sm font-semibold transition-colors"
            :class="draft.categoryId === category.id ? 'border-primary bg-primary/10' : 'hover:bg-muted'"
          >
            <input v-model="draft.categoryId" type="radio" :value="category.id" class="sr-only" />
            {{ category.name }}
            <span class="ml-auto text-xs text-muted-foreground">{{ category.adsCount }}</span>
          </label>
        </div>
      </fieldset>

      <fieldset v-else-if="step === 1" class="space-y-3">
        <legend class="text-lg font-black">Co sprzedajesz?</legend>
        <label class="block text-sm font-semibold" for="ad-title">Tytuł</label>
        <AppInput id="ad-title" v-model="draft.title" maxlength="90" placeholder="np. Rower górski Kross 27,5 cala" />
        <label class="block text-sm font-semibold" for="ad-description">Opis</label>
        <textarea
          id="ad-description"
          v-model="draft.description"
          rows="6"
          maxlength="4000"
          class="w-full rounded-2xl border bg-background px-3 py-2 text-sm"
          placeholder="Stan, wymiary, co w zestawie, powód sprzedaży…"
        />
        <div class="grid gap-3 sm:grid-cols-2">
          <div>
            <label class="block text-sm font-semibold" for="ad-city">Miasto</label>
            <AppInput id="ad-city" v-model="draft.city" placeholder="Biłgoraj" />
          </div>
          <div>
            <label class="block text-sm font-semibold" for="ad-location">Dzielnica / okolica</label>
            <AppInput id="ad-location" v-model="draft.location" placeholder="Centrum" />
          </div>
        </div>
      </fieldset>

      <fieldset v-else-if="step === 2" class="space-y-3">
        <legend class="text-lg font-black">Cena i kontakt</legend>
        <label class="block text-sm font-semibold" for="ad-price">Cena (zł)</label>
        <AppInput id="ad-price" v-model="draft.price" inputmode="decimal" placeholder="0" />
        <label class="block text-sm font-semibold" for="ad-phone">Telefon</label>
        <AppInput id="ad-phone" v-model="draft.contactPhone" inputmode="tel" placeholder="600 100 200" />
        <label class="block text-sm font-semibold" for="ad-name">Imię (opcjonalnie)</label>
        <AppInput id="ad-name" v-model="draft.contactName" placeholder="Anna" />
        <p class="text-xs text-muted-foreground">
          Zdjęcia dodasz po publikacji — wtedy wrócimy do tego ogłoszenia.
        </p>
      </fieldset>

      <section v-else class="space-y-4" data-testid="ad-preview">
        <h2 class="text-lg font-black">Podgląd ogłoszenia</h2>
        <article class="rounded-2xl border bg-background p-5">
          <h3 class="text-xl font-black">{{ draft.title || "Bez tytułu" }}</h3>
          <p class="mt-1 text-2xl font-black text-primary">{{ priceLabel }}</p>
          <p class="mt-2 whitespace-pre-line text-sm text-muted-foreground">{{ draft.description }}</p>
          <p class="mt-3 text-xs text-muted-foreground">
            {{ draft.city }}<template v-if="draft.location"> · {{ draft.location }}</template>
          </p>
          <p v-if="draft.contactPhone" class="mt-1 text-xs text-muted-foreground">
            Kontakt: {{ draft.contactName || "sprzedający" }} · {{ draft.contactPhone }}
          </p>
        </article>
      </section>

      <div class="flex flex-wrap items-center justify-between gap-2 border-t pt-4">
        <AppButton type="button" variant="outline" :disabled="step === 0" @click="back">
          <ArrowLeft class="h-4 w-4" aria-hidden="true" /> Wstecz
        </AppButton>

        <div class="flex gap-2">
          <AppButton type="button" variant="outline" @click="preview = !preview">
            <Eye class="h-4 w-4" aria-hidden="true" /> {{ preview ? "Ukryj podgląd" : "Podgląd" }}
          </AppButton>

          <AppButton v-if="step < STEPS.length - 1" type="submit" :disabled="!canContinue">
            Dalej <ArrowRight class="h-4 w-4" aria-hidden="true" />
          </AppButton>
          <AppButton
            v-else
            type="button"
            :disabled="publish.isPending.value"
            @click="publish.mutate()"
            data-testid="ad-publish"
          >
            <Loader2 v-if="publish.isPending.value" class="h-4 w-4 animate-spin" aria-hidden="true" />
            Opublikuj
          </AppButton>
        </div>
      </div>
    </form>

    <aside v-if="preview && step < STEPS.length - 1" class="mt-4 rounded-2xl border border-dashed p-5">
      <h2 class="text-sm font-bold uppercase tracking-wide text-muted-foreground">Podgląd na żywo</h2>
      <p class="mt-2 text-lg font-black">{{ draft.title || "Bez tytułu" }}</p>
      <p class="text-xl font-black text-primary">{{ priceLabel }}</p>
      <p class="mt-1 line-clamp-3 text-sm text-muted-foreground">{{ draft.description || "Opis pojawi się tutaj." }}</p>
    </aside>
  </div>
</template>
