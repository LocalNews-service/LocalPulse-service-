import { Link } from "react-router-dom";
import { Clock, Eye, Heart, Lock, MapPin, Navigation, Star } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import type { MarketplaceAd } from "@/Api/service/marketplace.service";
import { cn } from "@/lib/utils";

interface Props {
  ad: MarketplaceAd;
  onFavorite?: (ad: MarketplaceAd) => void;
  isFavorite?: boolean;
}

const fallbackImage = "https://images.unsplash.com/photo-1560518883-ce09059eeffa?w=800&auto=format&fit=crop&q=80";

export function formatMarketplacePrice(value: number) {
  if (value === 0) return "Za darmo";
  return new Intl.NumberFormat("pl-PL", {
    style: "currency",
    currency: "PLN",
    maximumFractionDigits: 0,
  }).format(value);
}

export function getMarketplaceTypeLabel(type: string) {
  if (type === "BUY") return "Kupię";
  if (type === "COMMUNITY") return "Społeczność";
  return "Sprzedam";
}

export function getConditionLabel(condition?: string) {
  switch (condition) {
    case "NEW":
      return "Nowy";
    case "USED_LIKE_NEW":
      return "Jak nowy";
    case "USED_GOOD":
      return "Bardzo dobry";
    case "USED_FAIR":
      return "Dostateczny";
    case "DAMAGED":
      return "Uszkodzony";
    case "NOT_APPLICABLE":
      return "Nie dotyczy";
    default:
      return "Używany";
  }
}

export default function MarketplaceAdCard({ ad, onFavorite, isFavorite }: Props) {
  const image = ad.images?.[0]?.url || fallbackImage;

  return (
    <article
      className={cn(
        "group relative flex h-full flex-col overflow-hidden rounded-3xl border bg-card shadow-sm transition hover:-translate-y-1 hover:shadow-xl",
        ad.isPromoted && "border-amber-400 bg-gradient-to-b from-amber-50/70 to-card ring-2 ring-amber-200/70"
      )}
    >
      {ad.isPromoted && (
        <div className="flex items-center justify-between bg-gradient-to-r from-amber-500 to-orange-500 px-3 py-1 text-[10px] font-black uppercase tracking-wide text-white">
          <span className="inline-flex items-center gap-1"><Star className="h-3 w-3 fill-white" /> Oferta wyróżniona</span>
          <span>Priorytet</span>
        </div>
      )}

      <Link to={`/ads/${ad.id}`} className="relative block h-52 overflow-hidden bg-muted">
        <img src={image} alt={ad.title} className="h-full w-full object-cover transition duration-500 group-hover:scale-105" />
        <Badge className="absolute left-3 top-3 shadow">{getMarketplaceTypeLabel(ad.type)}</Badge>
        <div className="absolute bottom-3 left-3 rounded-xl bg-background/95 px-3 py-1 text-lg font-black shadow">
          {formatMarketplacePrice(ad.price)}
        </div>
        {typeof ad.distanceKm === "number" && (
          <div className="absolute bottom-3 right-3 inline-flex items-center gap-1 rounded-xl bg-slate-950/90 px-2.5 py-1 text-xs font-bold text-white">
            <Navigation className="h-3 w-3" /> {ad.distanceKm} km
          </div>
        )}
        {ad.status === "RESERVED" && (
          <div className="absolute inset-0 flex items-center justify-center bg-amber-500/65 backdrop-blur-[2px]">
            <span className="inline-flex items-center gap-1 rounded-full bg-amber-950 px-4 py-2 text-sm font-black uppercase text-white">
              <Lock className="h-4 w-4" /> Zarezerwowane
            </span>
          </div>
        )}
        {ad.status === "SOLD" && (
          <div className="absolute inset-0 flex items-center justify-center bg-black/60 backdrop-blur-[2px]">
            <span className="-rotate-6 rounded-full bg-red-600 px-4 py-2 text-sm font-black uppercase text-white">
              Sprzedane
            </span>
          </div>
        )}
      </Link>

      <div className="flex flex-1 flex-col gap-3 p-4">
        <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
          <span className="truncate rounded-lg bg-muted px-2.5 py-1 font-bold text-foreground">
            {ad.category?.name ?? "Inne"}
          </span>
          <span className="inline-flex items-center gap-1"><Eye className="h-3.5 w-3.5" /> {ad.views}</span>
        </div>

        <Link to={`/ads/${ad.id}`} className="block">
          <h3 className="line-clamp-2 text-base font-black leading-snug transition group-hover:text-primary">
            {ad.title}
          </h3>
        </Link>
        <p className="line-clamp-2 text-sm text-muted-foreground">{ad.description}</p>

        <div className="mt-auto space-y-3 border-t pt-3">
          <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
            <span className="inline-flex min-w-0 items-center gap-1 truncate">
              <MapPin className="h-3.5 w-3.5 shrink-0" /> {ad.city}
            </span>
            <span className="inline-flex items-center gap-1 shrink-0">
              <Clock className="h-3.5 w-3.5" /> {new Date(ad.createdAt).toLocaleDateString("pl-PL", { day: "numeric", month: "short" })}
            </span>
          </div>

          <Button
            type="button"
            variant={isFavorite ? "default" : "outline"}
            size="sm"
            className={cn("w-full rounded-xl gap-2", isFavorite && "bg-red-600 hover:bg-red-700")}
            onClick={(event) => {
              event.preventDefault();
              onFavorite?.(ad);
            }}
          >
            <Heart className={cn("h-4 w-4", isFavorite && "fill-white")} />
            {isFavorite ? "Obserwujesz" : "Obserwuj"}
          </Button>
        </div>
      </div>
    </article>
  );
}
