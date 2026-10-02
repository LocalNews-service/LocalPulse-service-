import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Briefcase, HeartHandshake, MapPin, Plus, Search, ShoppingBag } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { useAuth } from "@/contexts/AuthContext";
import { fetchMyMarketplaceAds } from "@/Api/service/marketplace.service";
import { formatMarketplacePrice, getMarketplaceTypeLabel } from "@/components/marketplace/MarketplaceAdCard";

const quickTypes = [
  { label: "Praca", desc: "Oferty pracy i usługi", href: "/ads/new?type=SELL&category=Praca%20i%20usługi", icon: Briefcase },
  { label: "Zaginione", desc: "Osoba, zwierzę lub rzecz", href: "/ads/new?type=COMMUNITY&category=Zaginione%20i%20znalezione", icon: Search },
  { label: "Kupię", desc: "Czegoś szukam", href: "/ads/new?type=BUY", icon: ShoppingBag },
  { label: "Sprzedam / wymienię", desc: "Oferta lub wymiana", href: "/ads/new?type=SELL&category=Wymiana", icon: HeartHandshake },
];

export default function UserMarketplacePage() {
  const { getToken } = useAuth();
  const { data: ads = [], isLoading } = useQuery({
    queryKey: ["my-marketplace-ads"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchMyMarketplaceAds(token);
    },
  });

  return (
    <div className="space-y-8">
      <div className="flex flex-col gap-4 md:flex-row md:items-end md:justify-between">
        <div>
          <h1 className="text-3xl font-black">Moje ogłoszenia lokalne</h1>
          <p className="text-muted-foreground">
            Dodawaj ogłoszenia o pracy, zaginięciach, kupnie, sprzedaży i wymianie.
          </p>
        </div>
        <div className="flex flex-col gap-2 sm:flex-row">
          <Button asChild variant="outline" className="rounded-2xl"><Link to="/favorites">Obserwowane</Link></Button>
          <Button asChild className="rounded-2xl"><Link to="/ads/new"><Plus className="mr-2 h-4 w-4" /> Dodaj ogłoszenie</Link></Button>
        </div>
      </div>

      <div className="grid gap-4 md:grid-cols-4">
        {quickTypes.map((item) => (
          <Card key={item.label} className="border-none shadow-sm">
            <CardContent className="p-5">
              <item.icon className="mb-3 h-6 w-6 text-primary" />
              <h2 className="font-black">{item.label}</h2>
              <p className="mb-4 text-sm text-muted-foreground">{item.desc}</p>
              <Button asChild size="sm" variant="outline" className="w-full"><Link to={item.href}>Dodaj</Link></Button>
            </CardContent>
          </Card>
        ))}
      </div>

      <Card className="border-none shadow-sm">
        <CardContent className="p-5">
          <div className="mb-4 flex items-center justify-between">
            <div>
              <h2 className="font-black">Ogłoszeniowa mapa realtime</h2>
              <p className="text-sm text-muted-foreground">Mapa ofert znajduje się w sekcji ogłoszeń i używa lokalizacji GPS każdej oferty.</p>
            </div>
            <Button asChild variant="outline"><Link to="/ads"><MapPin className="mr-2 h-4 w-4" /> Otwórz mapę ofert</Link></Button>
          </div>
        </CardContent>
      </Card>

      <section className="space-y-3">
        <h2 className="text-xl font-black">Twoje aktywne wpisy</h2>
        {isLoading ? <p>Ładowanie…</p> : ads.length === 0 ? (
          <p className="rounded-2xl border border-dashed p-6 text-muted-foreground">Nie masz jeszcze ogłoszeń.</p>
        ) : ads.map((ad) => (
          <Card key={ad.id} className="border-none shadow-sm">
            <CardContent className="flex flex-col gap-3 p-4 md:flex-row md:items-center md:justify-between">
              <div>
                <div className="mb-1 flex gap-2"><Badge>{ad.status}</Badge><Badge variant="outline">{getMarketplaceTypeLabel(ad.type)}</Badge></div>
                <p className="font-semibold">{ad.title}</p>
                <p className="text-sm text-muted-foreground">{ad.city} · {formatMarketplacePrice(ad.price)}</p>
              </div>
              <Button asChild size="sm" variant="outline"><Link to={`/ads/${ad.id}`}>Podgląd</Link></Button>
            </CardContent>
          </Card>
        ))}
      </section>
    </div>
  );
}
