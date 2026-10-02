import { useMemo, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Grid3X3, ListFilter, Map, Plus, Search, SlidersHorizontal } from "lucide-react";
import Header from "@/components/Header";
import Footer from "@/components/footer";
import SEOHead from "@/components/SEOHead";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Badge } from "@/components/ui/badge";
import MarketplaceAdCard from "@/components/marketplace/MarketplaceAdCard";
import MarketplaceAdMap from "@/components/marketplace/MarketplaceAdMap";
import { useAuth } from "@/contexts/AuthContext";
import {
  fetchMarketplaceAds,
  fetchMarketplaceCategories,
  fetchMarketplaceFavorites,
  toggleMarketplaceFavorite,
  type MarketplaceAd,
} from "@/Api/service/marketplace.service";
import { toast } from "sonner";

export default function MarketplaceAdsPage() {
  const [params, setParams] = useSearchParams();
  const [mobileFilters, setMobileFilters] = useState(false);
  const [view, setView] = useState<"grid" | "map">("grid");
  const { token, isAuthenticated } = useAuth();
  const queryClient = useQueryClient();

  const filter = useMemo(
    () => ({
      type: params.get("type") || undefined,
      search: params.get("search") || undefined,
      category: params.get("category") || undefined,
      city: params.get("city") || undefined,
      minPrice: params.get("minPrice") ? Number(params.get("minPrice")) : undefined,
      maxPrice: params.get("maxPrice") ? Number(params.get("maxPrice")) : undefined,
      condition: params.get("condition") || undefined,
      sortBy: params.get("sortBy") || "newest",
      status: "ACTIVE",
    }),
    [params]
  );

  const { data: categories = [] } = useQuery({
    queryKey: ["marketplace-categories"],
    queryFn: fetchMarketplaceCategories,
  });

  const adsQuery = useQuery({
    queryKey: ["marketplace-ads", filter],
    queryFn: () => fetchMarketplaceAds(filter),
    staleTime: 20_000,
  });

  const favoritesQuery = useQuery({
    queryKey: ["marketplace-favorites"],
    enabled: Boolean(token),
    queryFn: () => fetchMarketplaceFavorites(token!),
  });

  const favoriteIds = new Set((favoritesQuery.data ?? []).map((ad) => ad.id));

  const favorite = useMutation({
    mutationFn: async (ad: MarketplaceAd) => {
      if (!token) throw new Error("Zaloguj się, aby zapisać ulubione.");
      return toggleMarketplaceFavorite(token, ad.id);
    },
    onSuccess: () => {
      toast.success("Zaktualizowano obserwowane ogłoszenia");
      queryClient.invalidateQueries({ queryKey: ["marketplace-favorites"] });
    },
    onError: (err: Error) => toast.error(err.message),
  });

  function updateParam(key: string, value?: string) {
    const next = new URLSearchParams(params);
    if (!value || value === "all") next.delete(key);
    else next.set(key, value);
    setParams(next);
  }

  function resetFilters() {
    setParams({});
  }

  const ads = adsQuery.data?.data ?? [];

  return (
    <div className="min-h-screen bg-background">
      <SEOHead title="Lokalno – Ogłoszenia" description="Portal ogłoszeń lokalnych: sprzedam, kupię i społeczność." />
      <Header />

      <main className="container py-8">
        <section className="mb-8 overflow-hidden rounded-[2rem] border bg-gradient-to-br from-slate-950 via-primary to-slate-900 p-6 text-primary-foreground shadow-xl md:p-10">
          <div className="grid gap-6 lg:grid-cols-[1fr_auto] lg:items-end">
            <div>
              <Badge className="mb-3 bg-white/15 text-white hover:bg-white/20">Zaimportowane z Biłgorajskie ogłoszenia</Badge>
              <h1 className="text-3xl font-black tracking-tight md:text-5xl">Lokalno – giełda, zlecenia i społeczność</h1>
              <p className="mt-3 max-w-2xl text-sm text-white/75 md:text-base">
                Pełny moduł ogłoszeń: podplatformy Sprzedam / Kupię / Społeczność, zdjęcia, GPS, ulubione, rezerwacje, wiadomości, opinie i zgłoszenia naruszeń.
              </p>
            </div>
            <Button asChild size="lg" className="rounded-2xl bg-white text-slate-950 hover:bg-white/90">
              <Link to={isAuthenticated ? "/ads/new" : "/login?mode=login&redirect=%2Fads%2Fnew"}>
                <Plus className="mr-2 h-5 w-5" /> Dodaj ogłoszenie
              </Link>
            </Button>
          </div>
        </section>

        <div className="mb-6 flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
          <div className="flex overflow-x-auto rounded-2xl border bg-card p-1 shadow-sm">
            {[
              ["", "Wszystkie"],
              ["SELL", "Sprzedam"],
              ["BUY", "Kupię"],
              ["COMMUNITY", "Społeczność"],
            ].map(([value, label]) => (
              <Button key={label} variant={(filter.type ?? "") === value ? "default" : "ghost"} size="sm" className="rounded-xl" onClick={() => updateParam("type", value)}>
                {label}
              </Button>
            ))}
          </div>
          <div className="flex gap-2">
            <Button variant={view === "grid" ? "default" : "outline"} size="sm" className="gap-2" onClick={() => setView("grid")}>
              <Grid3X3 className="h-4 w-4" /> Lista
            </Button>
            <Button variant={view === "map" ? "default" : "outline"} size="sm" className="gap-2" onClick={() => setView("map")}>
              <Map className="h-4 w-4" /> Mapa ofert
            </Button>
            <Button variant="outline" size="sm" className="gap-2 md:hidden" onClick={() => setMobileFilters(!mobileFilters)}>
              <SlidersHorizontal className="h-4 w-4" /> Filtry
            </Button>
          </div>
        </div>

        <div className="grid gap-6 lg:grid-cols-[280px_1fr]">
          <aside className={`${mobileFilters ? "block" : "hidden"} lg:block`}>
            <div className="sticky top-24 space-y-4 rounded-3xl border bg-card p-4 shadow-sm">
              <div className="flex items-center gap-2 font-black"><ListFilter className="h-4 w-4" /> Filtry</div>
              <div className="relative">
                <Search className="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
                <Input className="pl-9" placeholder="Szukaj ofert…" defaultValue={filter.search ?? ""} onKeyDown={(e) => {
                  if (e.key === "Enter") updateParam("search", (e.target as HTMLInputElement).value);
                }} />
              </div>
              <Select value={filter.category ?? "all"} onValueChange={(value) => updateParam("category", value)}>
                <SelectTrigger><SelectValue placeholder="Kategoria" /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">Wszystkie kategorie</SelectItem>
                  {categories.map((cat) => <SelectItem key={cat.id} value={cat.id}>{cat.name} ({cat.adsCount ?? 0})</SelectItem>)}
                </SelectContent>
              </Select>
              <Input placeholder="Miejscowość" defaultValue={filter.city ?? ""} onBlur={(e) => updateParam("city", e.target.value)} />
              <div className="grid grid-cols-2 gap-2">
                <Input type="number" placeholder="Cena od" defaultValue={filter.minPrice ?? ""} onBlur={(e) => updateParam("minPrice", e.target.value)} />
                <Input type="number" placeholder="Cena do" defaultValue={filter.maxPrice ?? ""} onBlur={(e) => updateParam("maxPrice", e.target.value)} />
              </div>
              <Select value={filter.condition ?? "all"} onValueChange={(value) => updateParam("condition", value)}>
                <SelectTrigger><SelectValue placeholder="Stan" /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">Dowolny stan</SelectItem>
                  <SelectItem value="NEW">Nowy</SelectItem>
                  <SelectItem value="USED_LIKE_NEW">Jak nowy</SelectItem>
                  <SelectItem value="USED_GOOD">Bardzo dobry</SelectItem>
                  <SelectItem value="USED_FAIR">Dostateczny</SelectItem>
                  <SelectItem value="DAMAGED">Uszkodzony</SelectItem>
                </SelectContent>
              </Select>
              <Select value={filter.sortBy ?? "newest"} onValueChange={(value) => updateParam("sortBy", value)}>
                <SelectTrigger><SelectValue placeholder="Sortuj" /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="newest">Najnowsze</SelectItem>
                  <SelectItem value="cheapest">Najtańsze</SelectItem>
                  <SelectItem value="most_expensive">Najdroższe</SelectItem>
                  <SelectItem value="views">Najpopularniejsze</SelectItem>
                </SelectContent>
              </Select>
              <Button variant="outline" className="w-full" onClick={resetFilters}>Wyczyść filtry</Button>
            </div>
          </aside>

          <section className="min-w-0">
            <div className="mb-4 flex items-center justify-between">
              <div>
                <h2 className="text-xl font-black">{adsQuery.isLoading ? "Ładowanie…" : `${ads.length} ofert`}</h2>
                <p className="text-sm text-muted-foreground">Promowane ogłoszenia są zawsze na górze wyników.</p>
              </div>
              {token && <Badge variant="outline">Obserwowane: {favoriteIds.size}</Badge>}
            </div>

            {view === "map" ? (
              <MarketplaceAdMap ads={ads} />
            ) : adsQuery.isLoading ? (
              <div className="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
                {Array.from({ length: 6 }).map((_, i) => <div key={i} className="h-96 animate-pulse rounded-3xl bg-muted" />)}
              </div>
            ) : ads.length === 0 ? (
              <div className="rounded-3xl border border-dashed p-12 text-center">
                <h3 className="text-xl font-black">Nie znaleziono ogłoszeń</h3>
                <p className="mt-2 text-muted-foreground">Zmień filtry albo dodaj pierwszą ofertę w tej kategorii.</p>
              </div>
            ) : (
              <div className="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
                {ads.map((ad) => (
                  <MarketplaceAdCard
                    key={ad.id}
                    ad={ad}
                    isFavorite={favoriteIds.has(ad.id)}
                    onFavorite={(item) => favorite.mutate(item)}
                  />
                ))}
              </div>
            )}
          </section>
        </div>
      </main>
      <Footer />
    </div>
  );
}
