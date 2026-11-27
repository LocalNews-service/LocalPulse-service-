<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute } from "vue-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { Clock, Globe, Loader2, MapPin, Navigation, Phone, Star } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { fetchBusiness, rateBusiness } from "@/api/directory.api";
import { navigationUrl, phoneHref, WEEKDAY_KEYS, WEEKDAY_LABELS } from "@/lib/directory";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { useSeo } from "@/composables/useSeo";

const route = useRoute();
const auth = useAuthStore();
const toast = useToastStore();
const queryClient = useQueryClient();

const slug = computed(() => String(route.params.slug ?? ""));
const business = useQuery({
  queryKey: computed(() => ["business", slug.value]),
  queryFn: () => fetchBusiness(slug.value),
  enabled: computed(() => slug.value.length > 0),
});

const item = computed(() => business.data.value);
const tel = computed(() => phoneHref(item.value?.phone));
const routeUrl = computed(() =>
  navigationUrl(item.value?.lat, item.value?.lng, item.value?.address ?? ""),
);

const rating = ref(0);
const reviewText = ref("");

const rate = useMutation({
  mutationFn: () => rateBusiness(auth.token ?? "", slug.value, rating.value, reviewText.value),
  onSuccess: () => {
    toast.success("Dziękujemy za ocenę");
    rating.value = 0;
    reviewText.value = "";
    void queryClient.invalidateQueries({ queryKey: ["business", slug.value] });
  },
  onError: (error: Error) => toast.error(error.message),
});

useSeo({
  title: computed(() => (item.value ? `${item.value.name} — katalog firm` : "Katalog firm")),
  description: computed(() => item.value?.description ?? ""),
  url: computed(() => `/firma/${slug.value}`),
});
</script>

<template>
  <div class="container py-8">
    <p v-if="business.isLoading.value" class="text-sm text-muted-foreground">Ładuję wizytówkę…</p>

    <div v-else-if="!item" class="rounded-3xl border border-dashed p-10 text-center">
      <h1 class="text-2xl font-black">Nie znaleźliśmy tej firmy</h1>
      <AppButton class="mt-4" to="/katalog-firm">Wróć do katalogu</AppButton>
    </div>

    <template v-else>
      <nav class="mb-3 text-sm text-muted-foreground">
        <RouterLink to="/katalog-firm" class="hover:text-primary">Katalog firm</RouterLink>
        <span aria-hidden="true"> / </span>
        <span>{{ item.category }}</span>
      </nav>

      <header class="mb-6 flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
        <div>
          <h1 class="text-3xl font-black md:text-4xl">{{ item.name }}</h1>
          <p class="mt-2 flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
            <span class="inline-flex items-center gap-1">
              <MapPin class="h-4 w-4" aria-hidden="true" /> {{ item.address }}
            </span>
            <span class="inline-flex items-center gap-1 font-semibold text-amber-600 dark:text-amber-300">
              <Star class="h-4 w-4" aria-hidden="true" />
              {{ item.rating.average.toFixed(1) }} ({{ item.rating.count }})
            </span>
            <span
              class="rounded-full px-2 py-0.5 text-xs font-bold"
              :class="item.isOpenNow ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300' : 'bg-muted text-muted-foreground'"
            >
              {{ item.isOpenNow ? "Teraz otwarte" : "Teraz zamknięte" }}
            </span>
          </p>
        </div>

        <div class="flex flex-wrap gap-2">
          <a
            v-if="tel"
            :href="tel"
            class="inline-flex items-center gap-2 rounded-2xl bg-primary px-4 py-2.5 text-sm font-bold text-primary-foreground hover:opacity-90"
          >
            <Phone class="h-4 w-4" aria-hidden="true" /> Zadzwoń
          </a>
          <a
            :href="routeUrl"
            target="_blank"
            rel="noreferrer"
            class="inline-flex items-center gap-2 rounded-2xl border px-4 py-2.5 text-sm font-bold hover:bg-muted"
          >
            <Navigation class="h-4 w-4" aria-hidden="true" /> Nawiguj
          </a>
          <a
            v-if="item.website"
            :href="item.website"
            target="_blank"
            rel="noreferrer nofollow"
            class="inline-flex items-center gap-2 rounded-2xl border px-4 py-2.5 text-sm font-bold hover:bg-muted"
          >
            <Globe class="h-4 w-4" aria-hidden="true" /> Strona
          </a>
        </div>
      </header>

      <div class="grid gap-6 lg:grid-cols-[1fr_360px]">
        <section class="space-y-6">
          <article class="rounded-3xl border bg-card p-6 shadow-sm">
            <h2 class="text-lg font-black">O firmie</h2>
            <p class="mt-2 whitespace-pre-line text-sm text-muted-foreground">{{ item.description }}</p>
          </article>

          <section class="rounded-3xl border bg-card p-6 shadow-sm" aria-labelledby="reviews-heading">
            <h2 id="reviews-heading" class="text-lg font-black">Opinie ({{ item.reviews.length }})</h2>

            <form v-if="auth.isAuthenticated" class="mt-4 space-y-3" @submit.prevent="rate.mutate()">
              <div class="flex gap-1" role="radiogroup" aria-label="Ocena">
                <button
                  v-for="value in 5"
                  :key="value"
                  type="button"
                  role="radio"
                  :aria-checked="rating === value"
                  class="text-2xl transition-transform hover:scale-110"
                  :class="value <= rating ? 'text-amber-500' : 'text-muted-foreground/40'"
                  @click="rating = value"
                >
                  ★
                </button>
              </div>
              <textarea
                v-model="reviewText"
                rows="3"
                maxlength="1200"
                class="w-full rounded-2xl border bg-background px-3 py-2 text-sm"
                placeholder="Napisz, co warto wiedzieć (opcjonalnie)"
              />
              <AppButton type="submit" :disabled="rating < 1 || rate.isPending.value">
                <Loader2 v-if="rate.isPending.value" class="h-4 w-4 animate-spin" aria-hidden="true" />
                Opublikuj opinię
              </AppButton>
            </form>
            <p v-else class="mt-3 text-sm text-muted-foreground">
              <RouterLink to="/login" class="font-semibold text-primary hover:underline">Zaloguj się</RouterLink>,
              aby ocenić firmę.
            </p>

            <ul v-if="item.reviews.length" class="mt-6 space-y-4">
              <li v-for="review in item.reviews" :key="review.id" class="border-t pt-4 first:border-0 first:pt-0">
                <div class="flex items-center justify-between gap-2">
                  <p class="text-sm font-bold">{{ review.user?.name ?? "Użytkownik" }}</p>
                  <p class="text-sm text-amber-600 dark:text-amber-300">
                    {{ "★".repeat(review.rating) }}
                  </p>
                </div>
                <p v-if="review.content" class="mt-1 text-sm text-muted-foreground">{{ review.content }}</p>
              </li>
            </ul>
            <p v-else class="mt-4 text-sm text-muted-foreground">Brak opinii — bądź pierwszy.</p>
          </section>
        </section>

        <aside class="space-y-4">
          <section class="rounded-3xl border bg-card p-6 shadow-sm" aria-labelledby="hours-heading">
            <h2 id="hours-heading" class="flex items-center gap-2 text-lg font-black">
              <Clock class="h-4 w-4" aria-hidden="true" /> Godziny otwarcia
            </h2>
            <dl v-if="item.openingHours" class="mt-3 space-y-1 text-sm">
              <div
                v-for="day in WEEKDAY_KEYS"
                :key="day"
                class="flex items-center justify-between gap-2 rounded-lg px-2 py-1"
              >
                <dt class="text-muted-foreground">{{ WEEKDAY_LABELS[day] }}</dt>
                <dd class="font-semibold">
                  {{ item.openingHours[day].closed ? "Zamknięte" : `${item.openingHours[day].open}–${item.openingHours[day].close}` }}
                </dd>
              </div>
            </dl>
            <p v-else class="mt-2 text-sm text-muted-foreground">Firma nie podała godzin.</p>
          </section>

          <section class="rounded-3xl border bg-card p-6 shadow-sm">
            <h2 class="text-lg font-black">Kontakt</h2>
            <ul class="mt-3 space-y-2 text-sm">
              <li v-if="item.phone"><a :href="tel ?? undefined" class="hover:text-primary">{{ item.phone }}</a></li>
              <li v-if="item.email"><a :href="`mailto:${item.email}`" class="hover:text-primary">{{ item.email }}</a></li>
              <li v-if="item.website">
                <a :href="item.website" target="_blank" rel="noreferrer nofollow" class="hover:text-primary">
                  {{ item.website }}
                </a>
              </li>
              <li class="text-muted-foreground">{{ item.address }}</li>
            </ul>
          </section>
        </aside>
      </div>
    </template>
  </div>
</template>
