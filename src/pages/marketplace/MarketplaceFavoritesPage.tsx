import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Heart } from "lucide-react";
import Header from "@/components/Header";
import Footer from "@/components/footer";
import SEOHead from "@/components/SEOHead";
import { Button } from "@/components/ui/button";
import MarketplaceAdCard from "@/components/marketplace/MarketplaceAdCard";
import { useAuth } from "@/contexts/AuthContext";
import { fetchMarketplaceFavorites, toggleMarketplaceFavorite, type MarketplaceAd } from "@/Api/service/marketplace.service";
import { toast } from "sonner";

export default function MarketplaceFavoritesPage() {
  const { token } = useAuth();
  const queryClient = useQueryClient();

  const { data: ads = [], isLoading } = useQuery({
    queryKey: ["marketplace-favorites"],
    enabled: Boolean(token),
    queryFn: () => fetchMarketplaceFavorites(token!),
  });

  const toggle = useMutation({
    mutationFn: (ad: MarketplaceAd) => {
      if (!token) throw new Error("Zaloguj się");
      return toggleMarketplaceFavorite(token, ad.id);
    },
    onSuccess: () => {
      toast.success("Zaktualizowano obserwowane");
      queryClient.invalidateQueries({ queryKey: ["marketplace-favorites"] });
    },
    onError: (err: Error) => toast.error(err.message),
  });

  return (
    <div className="min-h-screen bg-background">
      <SEOHead title="Obserwowane ogłoszenia" description="Twoje zapisane ogłoszenia lokalne." />
      <Header />
      <main className="container py-8">
        <div className="mb-6 flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
          <div>
            <h1 className="text-3xl font-black">Obserwowane ogłoszenia</h1>
            <p className="text-muted-foreground">Oferty zapisane z kart ogłoszeń i szczegółów.</p>
          </div>
          <Button asChild variant="outline"><Link to="/ads">Przeglądaj ogłoszenia</Link></Button>
        </div>

        {!token ? (
          <div className="rounded-3xl border p-10 text-center"><Heart className="mx-auto mb-3 h-12 w-12 text-muted-foreground" /><h2 className="font-black">Zaloguj się, aby obserwować ogłoszenia.</h2></div>
        ) : isLoading ? (
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">{Array.from({ length: 6 }).map((_, i) => <div key={i} className="h-96 animate-pulse rounded-3xl bg-muted" />)}</div>
        ) : ads.length === 0 ? (
          <div className="rounded-3xl border border-dashed p-12 text-center"><h2 className="text-xl font-black">Brak obserwowanych ogłoszeń</h2><p className="mt-2 text-muted-foreground">Kliknij „Obserwuj” na karcie ogłoszenia, aby dodać je tutaj.</p></div>
        ) : (
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {ads.map((ad) => <MarketplaceAdCard key={ad.id} ad={ad} isFavorite onFavorite={(item) => toggle.mutate(item)} />)}
          </div>
        )}
      </main>
      <Footer />
    </div>
  );
}
