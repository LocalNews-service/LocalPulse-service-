import { FormEvent, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AlertTriangle, ArrowLeft, Calendar, Eye, Heart, Lock, MapPin, MessageSquare, Send, Share2, Star, Tag, Truck, Video } from "lucide-react";
import Header from "@/components/Header";
import Footer from "@/components/footer";
import SEOHead from "@/components/SEOHead";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Textarea } from "@/components/ui/textarea";
import { Input } from "@/components/ui/input";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import MarketplaceAdCard, { formatMarketplacePrice, getConditionLabel, getMarketplaceTypeLabel } from "@/components/marketplace/MarketplaceAdCard";
import { useAuth } from "@/contexts/AuthContext";
import {
  commentMarketplaceAd,
  fetchMarketplaceAd,
  reactMarketplaceAd,
  reportMarketplaceAd,
  reserveMarketplaceAd,
  sendMarketplaceMessage,
  toggleMarketplaceFavorite,
} from "@/Api/service/marketplace.service";
import { toast } from "sonner";

export default function MarketplaceAdDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { token, isAuthenticated, user } = useAuth();
  const queryClient = useQueryClient();
  const [activeImage, setActiveImage] = useState(0);
  const [message, setMessage] = useState("Czy ogłoszenie jest aktualne?");
  const [comment, setComment] = useState("");
  const [reportNote, setReportNote] = useState("");
  const [reportOpen, setReportOpen] = useState(false);

  const query = useQuery({
    queryKey: ["marketplace-ad", id],
    enabled: Boolean(id),
    queryFn: () => fetchMarketplaceAd(id!),
  });

  const ad = query.data?.data;
  const similar = query.data?.similarAds ?? [];

  function requireToken() {
    if (!token) throw new Error("Zaloguj się, aby użyć tej funkcji.");
    return token;
  }

  const favorite = useMutation({
    mutationFn: (adId: string) => toggleMarketplaceFavorite(requireToken(), adId),
    onSuccess: () => toast.success("Zaktualizowano obserwowane ogłoszenia"),
    onError: (e: Error) => toast.error(e.message),
  });
  const reserve = useMutation({
    mutationFn: (adId: string) => reserveMarketplaceAd(requireToken(), adId),
    onSuccess: () => {
      toast.success("Zmieniono status rezerwacji");
      queryClient.invalidateQueries({ queryKey: ["marketplace-ad", id] });
    },
    onError: (e: Error) => toast.error(e.message),
  });
  const react = useMutation({
    mutationFn: (adId: string) => reactMarketplaceAd(requireToken(), adId, "LIKE"),
    onSuccess: () => {
      toast.success("Dodano reakcję");
      queryClient.invalidateQueries({ queryKey: ["marketplace-ad", id] });
    },
    onError: (e: Error) => toast.error(e.message),
  });
  const addComment = useMutation({
    mutationFn: (vars: { adId: string; content: string }) => commentMarketplaceAd(requireToken(), vars.adId, vars.content),
    onSuccess: () => {
      setComment("");
      queryClient.invalidateQueries({ queryKey: ["marketplace-ad", id] });
    },
    onError: (e: Error) => toast.error(e.message),
  });
  const contact = useMutation({
    mutationFn: (vars: { adId: string; receiverId: string; text: string }) =>
      sendMarketplaceMessage(requireToken(), { adId: vars.adId, receiverId: vars.receiverId, message: vars.text }),
    onSuccess: () => toast.success("Wiadomość wysłana"),
    onError: (e: Error) => toast.error(e.message),
  });
  const report = useMutation({
    mutationFn: (vars: { adId: string; note?: string }) => reportMarketplaceAd(requireToken(), vars.adId, "SPAM", vars.note),
    onSuccess: () => {
      setReportNote("");
      setReportOpen(false);
      toast.success("Zgłoszenie trafiło do redakcji");
    },
    onError: (e: Error) => toast.error(e.message),
  });

  if (query.isLoading) {
    return <div className="min-h-screen bg-background"><Header /><div className="container py-16"><div className="h-96 animate-pulse rounded-3xl bg-muted" /></div></div>;
  }

  if (!ad) {
    return <div className="min-h-screen bg-background"><Header /><div className="container py-16 text-center"><h1 className="text-3xl font-black">Ogłoszenie nie istnieje</h1><Button asChild className="mt-4"><Link to="/ads">Wróć do ogłoszeń</Link></Button></div></div>;
  }

  const images = ad.images?.length ? ad.images : [{ id: "fallback", url: "https://images.unsplash.com/photo-1560518883-ce09059eeffa?w=1200&auto=format&fit=crop&q=80" }];
  const isOwner = user?.id === ad.userId;
  const isCommunity = ad.type === "COMMUNITY";

  const onComment = (event: FormEvent) => {
    event.preventDefault();
    if (!comment.trim()) return;
    addComment.mutate({ adId: ad.id, content: comment });
  };

  return (
    <div className="min-h-screen bg-background">
      <SEOHead title={ad.title} description={ad.description.slice(0, 160)} />
      <Header />
      <main className="container py-8">
        <div className="mb-6 flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
          <Button variant="ghost" className="w-fit gap-2" onClick={() => navigate(-1)}><ArrowLeft className="h-4 w-4" /> Wróć</Button>
          <div className="flex flex-wrap gap-2">
            <Button variant="outline" className="gap-2" onClick={() => favorite.mutate(ad.id)}><Heart className="h-4 w-4" /> Obserwuj</Button>
            {!isOwner && <Button className="gap-2" onClick={() => reserve.mutate(ad.id)} disabled={reserve.isPending}><Lock className="h-4 w-4" /> {ad.status === "RESERVED" ? "Anuluj rezerwację" : "Zarezerwuj"}</Button>}
          </div>
        </div>

        <div className="grid gap-8 lg:grid-cols-12">
          <section className="space-y-6 lg:col-span-8">
            <div className="overflow-hidden rounded-[2rem] border bg-card shadow-sm">
              <div className="relative aspect-[16/10] bg-muted">
                <img src={images[activeImage]?.url} alt={ad.title} className="h-full w-full object-cover" />
                {ad.isPromoted && <Badge className="absolute left-4 top-4 bg-amber-500 text-white"><Star className="mr-1 h-3 w-3 fill-white" /> Wyróżnione</Badge>}
              </div>
              {images.length > 1 && <div className="grid grid-cols-5 gap-2 p-3">{images.map((img, index) => <button key={img.id} onClick={() => setActiveImage(index)} className={`aspect-square overflow-hidden rounded-xl border ${index === activeImage ? "border-primary" : "border-transparent"}`}><img src={img.url} alt="miniatura" className="h-full w-full object-cover" /></button>)}</div>}
            </div>

            <article className="rounded-[2rem] border bg-card p-6 shadow-sm md:p-8">
              <div className="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
                <div>
                  <div className="mb-3 flex flex-wrap gap-2">
                    <Badge>{getMarketplaceTypeLabel(ad.type)}</Badge>
                    <Badge variant="outline"><Tag className="mr-1 h-3 w-3" /> {ad.category?.name}</Badge>
                    <Badge variant="outline">Stan: {getConditionLabel(ad.condition)}</Badge>
                    {ad.status !== "ACTIVE" && <Badge variant="destructive">{ad.status}</Badge>}
                  </div>
                  <h1 className="text-3xl font-black leading-tight md:text-4xl">{ad.title}</h1>
                </div>
                <div className="rounded-2xl bg-muted px-5 py-3 text-3xl font-black">{formatMarketplacePrice(ad.price)}</div>
              </div>

              <div className="mt-6 grid gap-3 text-sm md:grid-cols-4">
                <div className="rounded-2xl bg-muted/60 p-3"><MapPin className="mb-1 h-4 w-4 text-primary" /> {ad.city}</div>
                <div className="rounded-2xl bg-muted/60 p-3"><Calendar className="mb-1 h-4 w-4 text-primary" /> {new Date(ad.createdAt).toLocaleDateString("pl-PL")}</div>
                <div className="rounded-2xl bg-muted/60 p-3"><Eye className="mb-1 h-4 w-4 text-primary" /> {ad.views} wyświetleń</div>
                <div className="rounded-2xl bg-muted/60 p-3"><Share2 className="mb-1 h-4 w-4 text-primary" /> ID: {ad.id.slice(0, 8)}</div>
              </div>

              <div className="mt-6 rounded-2xl border bg-muted/30 p-4 text-sm"><Truck className="mb-2 h-5 w-5 text-primary" /><b>Dostawa:</b> {ad.pickupPersonal ? "odbiór osobisty" : "bez odbioru osobistego"} · {ad.shippingAvailable ? "wysyłka dostępna" : "brak wysyłki"}</div>
              {ad.videoUrl && <a href={ad.videoUrl} target="_blank" rel="noreferrer" className="mt-4 flex items-center gap-2 rounded-2xl bg-slate-950 p-4 text-sm font-bold text-white"><Video className="h-5 w-5" /> Obejrzyj film prezentacyjny</a>}

              <div className="mt-8 space-y-3"><h2 className="border-l-4 border-primary pl-3 text-xl font-black">Opis</h2><p className="whitespace-pre-line leading-relaxed text-muted-foreground">{ad.description}</p></div>
              {ad.tags?.length > 0 && <div className="mt-6 flex flex-wrap gap-2">{ad.tags.map((tag) => <Link key={tag} to={`/ads?search=${encodeURIComponent(tag)}`}><Badge variant="secondary">{tag}</Badge></Link>)}</div>}
            </article>

            {isCommunity && (
              <section className="rounded-[2rem] border bg-card p-6 shadow-sm">
                <h2 className="mb-4 text-xl font-black">Reakcje i komentarze</h2>
                <Button variant="outline" className="mb-4" onClick={() => react.mutate(ad.id)}>Lubię to ({ad._count?.reactions ?? 0})</Button>
                <form onSubmit={onComment} className="mb-4 flex gap-2">
                  <Input value={comment} onChange={(e) => setComment(e.target.value)} placeholder="Dodaj komentarz…" />
                  <Button disabled={!isAuthenticated || addComment.isPending}><Send className="h-4 w-4" /></Button>
                </form>
                <div className="space-y-2">{(ad.comments ?? []).map((c) => <div key={c.id} className="rounded-xl border p-3 text-sm"><b>{c.user?.name ?? "Użytkownik"}</b><p className="text-muted-foreground">{c.content}</p></div>)}{!ad.comments?.length && <p className="text-sm text-muted-foreground">Brak komentarzy.</p>}</div>
              </section>
            )}

            <section className="rounded-[2rem] border bg-card p-6 shadow-sm">
              <h2 className="mb-4 flex items-center gap-2 text-xl font-black"><MapPin className="h-5 w-5 text-primary" /> Lokalizacja przybliżona</h2>
              <div className="flex h-64 items-center justify-center rounded-2xl bg-slate-900 text-center text-white"><div><MapPin className="mx-auto mb-3 h-10 w-10 text-primary" /><b>{ad.city}</b><p className="text-sm text-white/70">Pokazujemy tylko przybliżony obszar dla ochrony prywatności.</p></div></div>
            </section>
          </section>

          <aside className="space-y-6 lg:col-span-4">
            <div className="rounded-[2rem] border bg-card p-6 shadow-sm">
              <h2 className="text-xl font-black">Ogłoszeniodawca</h2>
              <p className="mt-2 font-semibold">{ad.user?.name ?? "Użytkownik"}</p>
              <p className="text-sm text-muted-foreground">{ad.user?.email}</p>
              {ad.user?.phone && <p className="text-sm text-muted-foreground">Tel. {ad.user.phone}</p>}
              {!isOwner && <div className="mt-4 space-y-2"><Textarea value={message} onChange={(e) => setMessage(e.target.value)} rows={4} /><Button className="w-full gap-2" disabled={!ad.user || contact.isPending} onClick={() => ad.user && contact.mutate({ adId: ad.id, receiverId: ad.user.id, text: message })}><MessageSquare className="h-4 w-4" /> Wyślij wiadomość</Button></div>}
            </div>
          </aside>
        </div>

        {similar.length > 0 && <section className="mt-10 border-t pt-8"><h2 className="mb-5 text-2xl font-black">Podobne ogłoszenia</h2><div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-4">{similar.map((item) => <MarketplaceAdCard key={item.id} ad={item} />)}</div></section>}

        <div className="mt-10 border-t pt-4 text-right">
          <Dialog open={reportOpen} onOpenChange={setReportOpen}>
            <DialogTrigger asChild><button className="text-xs text-muted-foreground underline-offset-4 hover:underline">Zgłoś naruszenie</button></DialogTrigger>
            <DialogContent>
              <DialogHeader><DialogTitle className="flex items-center gap-2"><AlertTriangle className="h-5 w-5 text-destructive" /> Zgłoś naruszenie</DialogTitle></DialogHeader>
              <Textarea value={reportNote} onChange={(e) => setReportNote(e.target.value)} placeholder="Krótko opisz problem z ogłoszeniem…" rows={5} />
              <Button variant="destructive" disabled={report.isPending} onClick={() => report.mutate({ adId: ad.id, note: reportNote })}>Wyślij zgłoszenie do redakcji</Button>
            </DialogContent>
          </Dialog>
        </div>
      </main>
      <Footer />
    </div>
  );
}
