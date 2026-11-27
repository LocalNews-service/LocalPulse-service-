<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useMutation, useQuery } from "@tanstack/vue-query";
import {
  ChevronLeft,
  ChevronRight,
  Flag,
  Heart,
  MapPin,
  MessageSquare,
  Send,
  ShieldCheck,
  Star,
  Tag,
  User,
} from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import AppButton from "@/components/ui/AppButton.vue";
import MarketplaceAdCard from "@/components/marketplace/MarketplaceAdCard.vue";
import ApproxLocationMap from "@/components/marketplace/ApproxLocationMap.vue";
import { ApiError } from "@/api/client";
import {
  commentMarketplaceAd,
  fetchMarketplaceAd,
  fetchMarketplaceComments,
  fetchSellerReviews,
  reactMarketplaceAd,
  registerMarketplaceAdView,
  reportMarketplaceAd,
  sendMarketplaceMessage,
} from "@/api/marketplace.api";
import { useAdsFavorites } from "@/composables/useAdsFavorites";
import { useSeo } from "@/composables/useSeo";
import { adStatusLabel, adTypeLabel, conditionLabel, formatAdPrice } from "@/lib/ads";
import { BRAND } from "@/lib/brand";
import { getLoginUrl } from "@/lib/auth-redirects";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const route = useRoute();
const router = useRouter();
const auth = useAuthStore();
const toast = useToastStore();
const favorites = useAdsFavorites();

const adId = computed(() => String(route.params.id ?? ""));
const activeImage = ref(0);
const messageText = ref("");
const commentText = ref("");
const showReport = ref(false);
const reportReason = ref("SPAM");
const reportNote = ref("");
const viewed = ref(false);

const adQuery = useQuery({
  queryKey: computed(() => ["marketplace", "ad", adId.value]),
  queryFn: () => fetchMarketplaceAd(adId.value),
  enabled: computed(() => Boolean(adId.value)),
});

const ad = computed(() => adQuery.data.value?.data ?? null);
const similar = computed(() => adQuery.data.value?.similarAds ?? []);
const images = computed(() => ad.value?.images ?? []);
const isOwner = computed(() => Boolean(ad.value && auth.user?.id === ad.value.userId));
const isCommunity = computed(() => ad.value?.type === "COMMUNITY");

const commentsQuery = useQuery({
  queryKey: computed(() => ["marketplace", "comments", adId.value]),
  queryFn: () => fetchMarketplaceComments(adId.value),
  enabled: computed(() => Boolean(adId.value)),
});

const reviewsQuery = useQuery({
  queryKey: computed(() => ["marketplace", "reviews", ad.value?.userId]),
  queryFn: () => fetchSellerReviews(ad.value?.userId as string),
  enabled: computed(() => Boolean(ad.value?.userId)),
});

useSeo({
  title: computed(() => ad.value?.title ?? "Ogłoszenie"),
  description: computed(() => {
    const item = ad.value;
    if (!item) return "Ogłoszenie w Panorama Kraju — sprzedam, kupię, oddam.";
    const place = item.city ? ` — ${item.city}` : "";
    return `${item.title}${place}. ${item.description}`.slice(0, 300);
  }),
  image: computed(() => ad.value?.images?.[0]?.url ?? undefined),
  url: computed(() => `/ads/${adId.value}`),
  type: "product",
  jsonLd: computed(() => {
    const item = ad.value;
    if (!item) return { "@type": "WebPage", name: "Ogłoszenie" };
    return {
      "@type": "Product",
      name: item.title,
      description: item.description,
      image: item.images?.map((photo) => photo.url) ?? [],
      category: item.category?.name ?? undefined,
      offers: {
        "@type": "Offer",
        price: item.price,
        priceCurrency: "PLN",
        availability: item.status === "ACTIVE" ? "https://schema.org/InStock" : "https://schema.org/SoldOut",
        areaServed: item.city ?? "Polska",
        url: `${BRAND.domain}/ads/${item.id}`,
      },
    };
  }),
});

watch(
  ad,
  (value) => {
    if (!value || viewed.value) return;
    viewed.value = true;
    void registerMarketplaceAdView(value.id).catch(() => undefined);
  },
  { immediate: true },
);

const contactHref = computed(() => {
  if (!ad.value) return getLoginUrl({ mode: "login", redirect: `/ads/${adId.value}` });
  if (!auth.isAuthenticated) {
    return getLoginUrl({ mode: "login", redirect: `/ads/${adId.value}` });
  }
  return `/messages/${encodeURIComponent(ad.value.userId)}?ad=${encodeURIComponent(ad.value.id)}`;
});

const messageMutation = useMutation({
  mutationFn: (text: string) => {
    if (!ad.value || !auth.token) throw new Error("Zaloguj się, aby wysłać wiadomość.");
    return sendMarketplaceMessage(auth.token, {
      receiverId: ad.value.userId,
      adId: ad.value.id,
      message: text,
    });
  },
  onSuccess: () => {
    messageText.value = "";
    toast.success("Wiadomość wysłana");
    void router.push(`/messages/${encodeURIComponent(ad.value?.userId ?? "")}`);
  },
  onError: (error: Error) => toast.error(error.message),
});

const commentMutation = useMutation({
  mutationFn: (text: string) => {
    if (!auth.token) throw new Error("Zaloguj się, aby komentować.");
    return commentMarketplaceAd(auth.token, adId.value, text);
  },
  onSuccess: () => {
    commentText.value = "";
    void commentsQuery.refetch();
  },
  onError: (error: Error) => toast.error(error.message),
});

const reactionMutation = useMutation({
  mutationFn: () => {
    if (!auth.token) throw new Error("Zaloguj się, aby zareagować.");
    return reactMarketplaceAd(auth.token, adId.value);
  },
  onSuccess: () => void adQuery.refetch(),
  onError: (error: Error) => toast.error(error.message),
});

const reportMutation = useMutation({
  mutationFn: () => {
    if (!auth.token) throw new Error("Zaloguj się, aby zgłosić ogłoszenie.");
    return reportMarketplaceAd(
      auth.token,
      adId.value,
      reportReason.value as never,
      reportNote.value || undefined,
    );
  },
  onSuccess: () => {
    showReport.value = false;
    reportNote.value = "";
    toast.success("Zgłoszenie przekazane moderatorom");
  },
  onError: (error: Error) => {
    const message =
      error instanceof ApiError && error.status === 409
        ? "To ogłoszenie zostało już przez Ciebie zgłoszone."
        : error.message;
    toast.error(message);
  },
});

function sendMessage(): void {
  const text = messageText.value.trim();
  if (!text) return;
  messageMutation.mutate(text);
}

function addComment(): void {
  const text = commentText.value.trim();
  if (!text) return;
  commentMutation.mutate(text);
}

function formatDate(value: string): string {
  return new Date(value).toLocaleString("pl-PL", {
    day: "numeric",
    month: "long",
    hour: "2-digit",
    minute: "2-digit",
  });
}
</script>

<template>
  <div class="container py-8">
    <AppButton variant="ghost" size="sm" class="mb-4" @click="router.back()">
      <ChevronLeft class="h-4 w-4" /> Wróć do listy
    </AppButton>

    <div v-if="adQuery.isLoading.value" class="h-96 animate-pulse rounded-3xl bg-muted" />

    <div v-else-if="!ad" class="rounded-3xl border border-dashed p-12 text-center">
      <h1 class="text-2xl font-black">Nie znaleziono ogłoszenia</h1>
      <p class="mt-2 text-muted-foreground">Oferta mogła zostać usunięta lub ukryta.</p>
      <AppButton class="mt-4" to="/ads">Przejdź do ogłoszeń</AppButton>
    </div>

    <template v-else>
      <div class="grid gap-8 lg:grid-cols-[1.6fr_1fr]">
        <div class="space-y-6">
          <section class="overflow-hidden rounded-3xl border bg-card shadow-sm">
            <div class="relative aspect-[16/10] bg-muted">
              <img
                v-if="images[activeImage]"
                :src="images[activeImage].url"
                :alt="ad.title"
                class="h-full w-full object-cover"
              />
              <div v-else class="flex h-full items-center justify-center text-muted-foreground">
                <Tag class="h-12 w-12 opacity-40" />
              </div>
              <div class="absolute left-4 top-4 flex gap-2">
                <AppBadge>{{ adTypeLabel(ad.type) }}</AppBadge>
                <AppBadge variant="secondary">{{ adStatusLabel(ad.status) }}</AppBadge>
              </div>
            </div>

            <div v-if="images.length > 1" class="flex gap-2 overflow-x-auto p-3">
              <button
                v-for="(image, index) in images"
                :key="image.id"
                type="button"
                class="h-16 w-24 shrink-0 overflow-hidden rounded-xl border-2"
                :class="index === activeImage ? 'border-primary' : 'border-transparent'"
                @click="activeImage = index"
              >
                <img :src="image.url" :alt="`Zdjęcie ${index + 1}`" class="h-full w-full object-cover" />
              </button>
            </div>
          </section>

          <section class="space-y-4 rounded-3xl border bg-card p-6 shadow-sm">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h1 class="text-2xl font-black md:text-3xl">{{ ad.title }}</h1>
                <div class="mt-2 flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
                  <span class="inline-flex items-center gap-1"><MapPin class="h-4 w-4" /> {{ ad.city }}</span>
                  <span class="inline-flex items-center gap-1"><Tag class="h-4 w-4" /> {{ conditionLabel(ad.condition) }}</span>
                  <span>{{ formatDate(ad.createdAt) }}</span>
                </div>
              </div>
              <div class="text-right">
                <div class="text-3xl font-black">{{ formatAdPrice(ad.price) }}</div>
                <div v-if="ad.isNegotiable" class="text-xs font-semibold text-emerald-600">Do negocjacji</div>
              </div>
            </div>

            <p class="whitespace-pre-line text-base leading-relaxed">{{ ad.description }}</p>

            <div v-if="ad.tags?.length" class="flex flex-wrap gap-2">
              <span v-for="tag in ad.tags" :key="tag" class="rounded-full bg-muted px-3 py-1 text-xs font-semibold">
                #{{ tag }}
              </span>
            </div>

            <div class="flex flex-wrap gap-3 border-t pt-4 text-sm">
              <span v-if="ad.pickupPersonal" class="inline-flex items-center gap-1 text-muted-foreground">
                <ShieldCheck class="h-4 w-4" /> Odbiór osobisty
              </span>
              <span v-if="ad.shippingAvailable" class="inline-flex items-center gap-1 text-muted-foreground">
                <Send class="h-4 w-4" /> Możliwa wysyłka
              </span>
              <span class="inline-flex items-center gap-1 text-muted-foreground">
                <User class="h-4 w-4" /> {{ ad.views }} wyświetleń
              </span>
            </div>
          </section>

          <section v-if="ad.lat !== null && ad.lng !== null" class="space-y-3 rounded-3xl border bg-card p-6 shadow-sm">
            <h2 class="text-lg font-black">Lokalizacja</h2>
            <ApproxLocationMap :lat="ad.lat" :lng="ad.lng" :city="ad.city" />
          </section>

          <section class="space-y-4 rounded-3xl border bg-card p-6 shadow-sm">
            <div class="flex items-center justify-between">
              <h2 class="text-lg font-black">Komentarze ({{ commentsQuery.data.value?.length ?? 0 }})</h2>
              <AppButton size="sm" variant="ghost" :disabled="!auth.isAuthenticated" @click="reactionMutation.mutate()">
                <Heart class="h-4 w-4" /> Polub ({{ ad._count.reactions }})
              </AppButton>
            </div>

            <form v-if="auth.isAuthenticated" class="flex gap-2" @submit.prevent="addComment">
              <input
                v-model="commentText"
                class="flex h-10 w-full rounded-xl border border-input bg-background px-3 text-sm"
                placeholder="Napisz komentarz…"
                data-testid="ad-comment-input"
              />
              <AppButton type="submit" :disabled="commentMutation.isPending.value">Dodaj</AppButton>
            </form>
            <p v-else class="text-sm text-muted-foreground">
              <RouterLink :to="getLoginUrl({ mode: 'login', redirect: `/ads/${ad.id}` })" class="font-semibold text-primary">
                Zaloguj się
              </RouterLink>
              , aby komentować.
            </p>

            <p v-if="!commentsQuery.data.value?.length" class="text-sm text-muted-foreground">
              Brak komentarzy. Bądź pierwszy.
            </p>
            <ul v-else class="space-y-3">
              <li
                v-for="comment in commentsQuery.data.value"
                :key="comment.id"
                class="rounded-2xl bg-muted/60 p-3 text-sm"
              >
                <div class="mb-1 flex items-center justify-between text-xs font-semibold text-muted-foreground">
                  <span>{{ comment.user?.name ?? "Użytkownik" }}</span>
                  <span>{{ formatDate(comment.createdAt) }}</span>
                </div>
                {{ comment.content }}
              </li>
            </ul>
          </section>
        </div>

        <aside class="space-y-5">
          <section class="space-y-4 rounded-3xl border bg-card p-6 shadow-sm">
            <div class="flex items-center gap-3">
              <div class="flex h-12 w-12 items-center justify-center rounded-full bg-primary/10 text-lg font-black text-primary">
                {{ ad.user?.name?.charAt(0) ?? "U" }}
              </div>
              <div>
                <div class="font-bold">{{ ad.user?.name ?? "Sprzedający" }}</div>
                <div class="flex items-center gap-1 text-xs text-muted-foreground">
                  <Star class="h-3 w-3 fill-amber-400 text-amber-400" />
                  {{ reviewsQuery.data.value?.average?.toFixed(1) ?? "—" }}
                  ({{ reviewsQuery.data.value?.data?.length ?? 0 }} opinii)
                </div>
              </div>
            </div>

            <template v-if="!isOwner">
              <textarea
                v-model="messageText"
                rows="3"
                class="w-full rounded-xl border border-input bg-background p-3 text-sm"
                placeholder="Napisz wiadomość do sprzedającego…"
                data-testid="ad-message-input"
              />
              <AppButton block :disabled="messageMutation.isPending.value" @click="sendMessage">
                <MessageSquare class="h-4 w-4" /> Napisz wiadomość
              </AppButton>
              <AppButton
                variant="outline"
                block
                :disabled="favorites.isToggling.value"
                @click="auth.isAuthenticated ? favorites.toggle(ad.id) : router.push(contactHref)"
              >
                <Heart class="h-4 w-4" :class="favorites.isFavorite(ad.id) && 'fill-current text-red-600'" />
                {{ favorites.isFavorite(ad.id) ? "Obserwujesz" : "Obserwuj ogłoszenie" }}
              </AppButton>
              <AppButton variant="ghost" block size="sm" @click="showReport = !showReport">
                <Flag class="h-4 w-4" /> Zgłoś ogłoszenie
              </AppButton>

              <form v-if="showReport" class="space-y-2 rounded-2xl bg-muted/60 p-3" @submit.prevent="reportMutation.mutate()">
                <select v-model="reportReason" class="h-10 w-full rounded-xl border border-input bg-background px-3 text-sm">
                  <option value="SPAM">Spam lub reklama</option>
                  <option value="FRAUD">Oszustwo</option>
                  <option value="ILLEGAL_CONTENT">Treść niezgodna z prawem</option>
                  <option value="DUPLICATE">Duplikat</option>
                </select>
                <textarea
                  v-model="reportNote"
                  rows="2"
                  class="w-full rounded-xl border border-input bg-background p-2 text-sm"
                  placeholder="Szczegóły (opcjonalnie)"
                />
                <AppButton type="submit" size="sm" variant="destructive" block>Wyślij zgłoszenie</AppButton>
              </form>
            </template>

            <template v-else>
              <p class="rounded-2xl bg-amber-50 p-3 text-sm text-amber-900">To Twoje ogłoszenie.</p>
              <AppButton block variant="outline" :to="`/ads/${ad.id}/edit`">Edytuj ogłoszenie</AppButton>
            </template>

            <p v-if="isCommunity" class="rounded-2xl bg-muted p-3 text-xs text-muted-foreground">
              Ogłoszenie grzecznościowe — bez transakcji, kontakt bezpośredni.
            </p>
          </section>

          <section class="rounded-3xl border bg-card p-6 shadow-sm">
            <h2 class="mb-3 text-sm font-black uppercase tracking-wide text-muted-foreground">Opinie o sprzedającym</h2>
            <p v-if="!reviewsQuery.data.value?.data?.length" class="text-sm text-muted-foreground">
              Brak opinii.
            </p>
            <ul v-else class="space-y-3">
              <li
                v-for="review in reviewsQuery.data.value.data.slice(0, 4)"
                :key="review.id"
                class="rounded-2xl bg-muted/60 p-3 text-sm"
              >
                <div class="flex items-center gap-1 text-amber-500">
                  <Star v-for="index in review.rating" :key="index" class="h-3 w-3 fill-amber-400" />
                </div>
                <p class="mt-1">{{ review.comment || "Bez komentarza" }}</p>
              </li>
            </ul>
          </section>

          <section v-if="ad.videoUrl" class="rounded-3xl border bg-card p-6 shadow-sm">
            <h2 class="mb-3 text-sm font-black uppercase tracking-wide text-muted-foreground">Wideo</h2>
            <a :href="ad.videoUrl" target="_blank" rel="noopener" class="text-sm font-semibold text-primary">
              Obejrzyj nagranie
            </a>
          </section>
        </aside>
      </div>

      <section v-if="similar.length" class="mt-12 space-y-4">
        <div class="flex items-center justify-between">
          <h2 class="text-xl font-black">Podobne ogłoszenia</h2>
          <AppButton variant="ghost" size="sm" to="/ads">
            Zobacz wszystkie <ChevronRight class="h-4 w-4" />
          </AppButton>
        </div>
        <div class="grid gap-5 sm:grid-cols-2 xl:grid-cols-4">
          <MarketplaceAdCard
            v-for="item in similar"
            :key="item.id"
            :ad="item"
            :is-favorite="favorites.isFavorite(item.id)"
            :favorite-enabled="auth.isAuthenticated"
            @favorite="favorites.toggle"
          />
        </div>
      </section>
    </template>
  </div>
</template>
