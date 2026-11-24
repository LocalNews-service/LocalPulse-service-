import { computed } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import {
  fetchMarketplaceFavorites,
  toggleMarketplaceFavorite,
} from "@/api/marketplace.api";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

export const FAVORITES_QUERY_KEY = ["marketplace", "favorites"] as const;

export function useAdsFavorites() {
  const auth = useAuthStore();
  const toast = useToastStore();
  const queryClient = useQueryClient();
  const token = computed(() => auth.token);

  const favoritesQuery = useQuery({
    queryKey: FAVORITES_QUERY_KEY,
    queryFn: () => fetchMarketplaceFavorites(token.value as string),
    enabled: computed(() => Boolean(token.value)),
    staleTime: 30_000,
  });

  const favoriteIds = computed(
    () => new Set((favoritesQuery.data.value ?? []).map((ad) => ad.id)),
  );

  const toggle = useMutation({
    mutationFn: (adId: string) => {
      if (!token.value) throw new Error("Zaloguj się, aby obserwować ogłoszenia.");
      return toggleMarketplaceFavorite(token.value, adId);
    },
    onSuccess: (result) => {
      toast.success(result.isFavorite ? "Dodano do obserwowanych" : "Usunięto z obserwowanych");
      void queryClient.invalidateQueries({ queryKey: FAVORITES_QUERY_KEY });
    },
    onError: (error: Error) => toast.error(error.message),
  });

  function isFavorite(adId: string): boolean {
    return favoriteIds.value.has(adId);
  }

  return {
    favorites: favoritesQuery.data,
    isLoading: favoritesQuery.isLoading,
    favoriteIds,
    isFavorite,
    toggle: (adId: string) => toggle.mutate(adId),
    isToggling: toggle.isPending,
  };
}
