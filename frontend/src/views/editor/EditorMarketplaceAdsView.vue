<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { ExternalLink, ShieldCheck, Star } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import AppButton from "@/components/ui/AppButton.vue";
import { fetchEditorMarketplaceAds, setMarketplaceAdStatus } from "@/api/marketplace.api";
import { adStatusLabel, adTypeLabel, formatAdPrice } from "@/lib/ads";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const auth = useAuthStore();
const toast = useToastStore();

const adsQuery = useQuery({
  queryKey: ["editor", "marketplace", "ads"],
  queryFn: () => fetchEditorMarketplaceAds(),
  staleTime: 15_000,
});

const ads = computed(() => adsQuery.data.value?.data ?? []);

const STATUS_VARIANTS: Record<string, string> = {
  ACTIVE: "bg-success/15 text-success",
  RESERVED: "bg-urgent/15 text-urgent",
  SOLD: "bg-border text-foreground/80",
  HIDDEN: "bg-destructive/12 text-destructive",
};

async function hide(id: string): Promise<void> {
  if (!auth.token) return;
  try {
    await setMarketplaceAdStatus(auth.token, id, "HIDDEN");
    toast.success("Ogłoszenie ukryte");
    await adsQuery.refetch();
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "Błąd operacji");
  }
}

async function restore(id: string): Promise<void> {
  if (!auth.token) return;
  try {
    await setMarketplaceAdStatus(auth.token, id, "ACTIVE");
    toast.success("Ogłoszenie przywrócone");
    await adsQuery.refetch();
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "Błąd operacji");
  }
}
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-black">Moderacja ogłoszeń</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        Podgląd wszystkich ofert z giełdy lokalnej. Możesz ukryć ofertę naruszającą regulamin.
      </p>
    </div>

    <p v-if="adsQuery.isLoading.value" class="text-sm text-muted-foreground">Ładowanie…</p>
    <p v-else-if="!ads.length" class="rounded-2xl border border-dashed p-8 text-center text-sm text-muted-foreground">
      Brak ogłoszeń.
    </p>

    <div v-else class="overflow-x-auto rounded-2xl border bg-card shadow-sm">
      <table class="w-full min-w-[860px] text-sm">
        <thead class="border-b bg-muted/50 text-left text-xs uppercase tracking-wide text-muted-foreground">
          <tr>
            <th class="px-4 py-3">Ogłoszenie</th>
            <th class="px-4 py-3">Kategoria</th>
            <th class="px-4 py-3">Autor</th>
            <th class="px-4 py-3">Cena</th>
            <th class="px-4 py-3">Status</th>
            <th class="px-4 py-3 text-right">Akcje</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="ad in ads" :key="ad.id" class="border-b last:border-0">
            <td class="px-4 py-3">
              <div class="flex items-center gap-2">
                <Star v-if="ad.isPromoted" class="h-3.5 w-3.5 fill-amber-400 text-amber-400" />
                <span class="font-semibold">{{ ad.title }}</span>
              </div>
              <div class="text-xs text-muted-foreground">{{ adTypeLabel(ad.type) }} · {{ ad.city }}</div>
            </td>
            <td class="px-4 py-3 text-muted-foreground">{{ ad.category?.name ?? "—" }}</td>
            <td class="px-4 py-3 text-muted-foreground">{{ ad.user?.name ?? "—" }}</td>
            <td class="px-4 py-3 font-semibold">{{ formatAdPrice(ad.price) }}</td>
            <td class="px-4 py-3">
              <span
                class="inline-flex rounded-md px-2 py-0.5 text-xs font-semibold"
                :class="STATUS_VARIANTS[ad.status] ?? 'bg-muted'"
              >
                {{ adStatusLabel(ad.status) }}
              </span>
              <AppBadge v-if="ad._count.reports > 0" variant="destructive" class="ml-2">
                {{ ad._count.reports }} zgł.
              </AppBadge>
            </td>
            <td class="px-4 py-3">
              <div class="flex justify-end gap-2">
                <AppButton size="sm" variant="ghost" :to="`/ads/${ad.id}`">
                  <ExternalLink class="h-3.5 w-3.5" /> Podgląd
                </AppButton>
                <AppButton
                  v-if="ad.status !== 'HIDDEN'"
                  size="sm"
                  variant="destructive"
                  @click="hide(ad.id)"
                >
                  Ukryj
                </AppButton>
                <AppButton v-else size="sm" variant="outline" @click="restore(ad.id)">
                  <ShieldCheck class="h-3.5 w-3.5" /> Przywróć
                </AppButton>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
