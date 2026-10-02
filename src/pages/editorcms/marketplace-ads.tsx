import { useState } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Eye, EyeOff, Lock, Megaphone, ShieldCheck, Star } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { useAuth } from "@/contexts/AuthContext";
import { fetchEditorMarketplaceAds, updateEditorMarketplaceAd } from "@/Api/service/marketplaceAdmin.service";
import type { MarketplaceAdStatus } from "@/Api/service/marketplace.service";
import { formatMarketplacePrice, getMarketplaceTypeLabel } from "@/components/marketplace/MarketplaceAdCard";
import { toast } from "sonner";

export default function EditorMarketplaceAdsPage() {
  const { getToken } = useAuth();
  const queryClient = useQueryClient();
  const [status, setStatus] = useState<MarketplaceAdStatus | "ALL">("ALL");

  const { data, isLoading } = useQuery({
    queryKey: ["editor-marketplace-ads", status],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorMarketplaceAds(token, status);
    },
  });

  const update = useMutation({
    mutationFn: async ({ id, nextStatus, isPromoted }: { id: string; nextStatus?: MarketplaceAdStatus; isPromoted?: boolean }) => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return updateEditorMarketplaceAd(token, id, { status: nextStatus, isPromoted });
    },
    onSuccess: () => {
      toast.success("Ogłoszenie zmoderowane");
      queryClient.invalidateQueries({ queryKey: ["editor-marketplace-ads"] });
    },
    onError: (err: Error) => toast.error(err.message),
  });

  const ads = data?.data ?? [];

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
        <div>
          <h1 className="text-3xl font-black">Moderacja ogłoszeń</h1>
          <p className="text-muted-foreground">
            Zarządzaj ofertami z modułu Lokalno: aktywuj, rezerwuj, ukrywaj i promuj ogłoszenia.
          </p>
        </div>
        <Select value={status} onValueChange={(value) => setStatus(value as MarketplaceAdStatus | "ALL")}>
          <SelectTrigger className="w-56"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="ALL">Wszystkie widoczne</SelectItem>
            <SelectItem value="ACTIVE">Aktywne</SelectItem>
            <SelectItem value="RESERVED">Zarezerwowane</SelectItem>
            <SelectItem value="SOLD">Sprzedane</SelectItem>
            <SelectItem value="HIDDEN">Ukryte</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {isLoading ? <p>Ładowanie…</p> : ads.length === 0 ? (
        <p className="rounded-2xl border border-dashed p-8 text-muted-foreground">Brak ogłoszeń w tym filtrze.</p>
      ) : (
        <div className="space-y-4">
          {ads.map((ad) => (
            <Card key={ad.id} className="border-none shadow-sm">
              <CardContent className="flex flex-col gap-4 p-5 md:flex-row md:items-center md:justify-between">
                <div className="min-w-0">
                  <div className="mb-2 flex flex-wrap gap-2">
                    <Badge>{ad.status}</Badge>
                    <Badge variant="outline">{getMarketplaceTypeLabel(ad.type)}</Badge>
                    {ad.isPromoted && <Badge className="bg-amber-500 text-white"><Star className="mr-1 h-3 w-3" /> Promowane</Badge>}
                  </div>
                  <p className="font-black">{ad.title}</p>
                  <p className="text-sm text-muted-foreground">
                    {ad.city} · {formatMarketplacePrice(ad.price)} · {ad.user?.name ?? "użytkownik"}
                  </p>
                </div>
                <div className="flex flex-wrap gap-2">
                  <Button size="sm" variant="outline" asChild><Link to={`/ads/${ad.id}`} target="_blank"><Eye className="mr-1 h-4 w-4" /> Podgląd</Link></Button>
                  <Button size="sm" onClick={() => update.mutate({ id: ad.id, nextStatus: "ACTIVE" })}><ShieldCheck className="mr-1 h-4 w-4" /> Aktywuj</Button>
                  <Button size="sm" variant="outline" onClick={() => update.mutate({ id: ad.id, nextStatus: "RESERVED" })}><Lock className="mr-1 h-4 w-4" /> Rezerwuj</Button>
                  <Button size="sm" variant="destructive" onClick={() => update.mutate({ id: ad.id, nextStatus: "HIDDEN" })}><EyeOff className="mr-1 h-4 w-4" /> Ukryj</Button>
                  <Button size="sm" variant="outline" onClick={() => update.mutate({ id: ad.id, isPromoted: !ad.isPromoted })}><Megaphone className="mr-1 h-4 w-4" /> {ad.isPromoted ? "Cofnij promo" : "Promuj"}</Button>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
