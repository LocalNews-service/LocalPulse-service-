import { computed, ref } from "vue";
import { defineStore } from "pinia";
import { fetchMarketplaceConversations } from "@/api/marketplace.api";
import { useAuthStore } from "@/stores/auth";
import type { MarketplaceConversation } from "@/types";

export const useConversationsStore = defineStore("conversations", () => {
  const auth = useAuthStore();
  const items = ref<MarketplaceConversation[]>([]);
  const isLoading = ref(false);
  const loadedAt = ref(0);

  const total = computed(() => items.value.length);
  const unread = computed(() => items.value.filter((item) => item.unreadCount > 0).length);

  async function load(force = false): Promise<void> {
    if (!auth.token) return;
    if (!force && Date.now() - loadedAt.value < 20_000) return;

    isLoading.value = true;
    try {
      items.value = await fetchMarketplaceConversations(auth.token);
      loadedAt.value = Date.now();
    } finally {
      isLoading.value = false;
    }
  }

  function reset(): void {
    items.value = [];
    loadedAt.value = 0;
  }

  return { items, isLoading, total, unread, load, reset };
});
