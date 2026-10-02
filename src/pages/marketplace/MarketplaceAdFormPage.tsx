import { ChangeEvent, FormEvent, useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Camera, CheckCircle, CreditCard, MapPin, PlusCircle, ShieldCheck, Sparkles, Tag, Trash2, Truck } from "lucide-react";
import Header from "@/components/Header";
import Footer from "@/components/footer";
import SEOHead from "@/components/SEOHead";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import { fetchMarketplaceCategories, createMarketplaceAd, type MarketplaceAdInput, type MarketplaceAdType, type MarketplaceCondition } from "@/Api/service/marketplace.service";
import { useAuth } from "@/contexts/AuthContext";
import MarketplaceApproxLocationMap, { anonymizeCoords, type ApproxCoords } from "@/components/marketplace/MarketplaceApproxLocationMap";
import { toast } from "sonner";

const cityFallback: Record<string, ApproxCoords> = {
  bilgoraj: { lat: 50.54, lng: 22.72 },
  "biłgoraj": { lat: 50.54, lng: 22.72 },
  frampol: { lat: 50.67, lng: 22.67 },
  tarnogrod: { lat: 50.36, lng: 22.74 },
  "tarnogród": { lat: 50.36, lng: 22.74 },
  jozefow: { lat: 50.48, lng: 23.05 },
  "józefów": { lat: 50.48, lng: 23.05 },
};

const plans = [
  { id: "NONE", title: "Bez wyróżnienia", price: "0 zł", desc: "Ogłoszenie będzie widoczne standardowo." },
  { id: "PROMO_7D", title: "Wyróżnienie 7 dni", price: "19 zł", desc: "Złota ramka i wyższa pozycja przez tydzień." },
  { id: "VIP_30D", title: "VIP 30 dni", price: "49 zł", desc: "Najwyższy priorytet i wyróżnienie przez miesiąc." },
];

function approxForCity(city: string): ApproxCoords {
  const key = city.trim().toLowerCase();
  return cityFallback[key] ?? { lat: 50.54, lng: 22.72 };
}

async function filesToDataUrls(files: FileList) {
  const selected = Array.from(files).slice(0, 10);
  return Promise.all(
    selected.map(
      (file) =>
        new Promise<string>((resolve, reject) => {
          if (file.size > 900_000) {
            reject(new Error(`Plik ${file.name} jest za duży. Maksymalnie ok. 900 KB na zdjęcie.`));
            return;
          }
          const reader = new FileReader();
          reader.onload = () => resolve(String(reader.result));
          reader.onerror = () => reject(new Error("Nie udało się odczytać zdjęcia."));
          reader.readAsDataURL(file);
        })
    )
  );
}

export default function MarketplaceAdFormPage() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { token, isAuthenticated, isLoading } = useAuth();
  const initialType = (searchParams.get("type") as MarketplaceAdType | null) ?? "SELL";
  const [step, setStep] = useState<"form" | "promotion" | "success">("form");
  const [createdAdId, setCreatedAdId] = useState<string | null>(null);
  const [draft, setDraft] = useState<MarketplaceAdInput | null>(null);
  const [selectedPlan, setSelectedPlan] = useState("NONE");
  const [paymentMethod, setPaymentMethod] = useState("blik");
  const [paymentCode, setPaymentCode] = useState("");

  const [type, setType] = useState<MarketplaceAdType>(["SELL", "BUY", "COMMUNITY"].includes(initialType) ? initialType : "SELL");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [price, setPrice] = useState("0");
  const [isNegotiable, setIsNegotiable] = useState(false);
  const [condition, setCondition] = useState<MarketplaceCondition>("USED_GOOD");
  const [city, setCity] = useState("Biłgoraj");
  const [coords, setCoords] = useState<ApproxCoords>({ lat: 50.54, lng: 22.72 });
  const [categoryId, setCategoryId] = useState("");
  const [subcategory, setSubcategory] = useState("");
  const [videoUrl, setVideoUrl] = useState("");
  const [pickupPersonal, setPickupPersonal] = useState(true);
  const [shippingAvailable, setShippingAvailable] = useState(false);
  const [tags, setTags] = useState("");
  const [images, setImages] = useState<string[]>([]);

  const { data: categories = [] } = useQuery({ queryKey: ["marketplace-categories"], queryFn: fetchMarketplaceCategories });

  useEffect(() => {
    const categoryName = searchParams.get("category");
    if (!categoryName || categoryId || categories.length === 0) return;
    const match = categories.find((cat) => cat.name.toLowerCase() === categoryName.toLowerCase());
    if (match) setCategoryId(match.id);
  }, [categories, categoryId, searchParams]);

  useEffect(() => {
    if (!isLoading && !isAuthenticated) navigate("/login?mode=login&redirect=%2Fads%2Fnew", { replace: true });
  }, [isAuthenticated, isLoading, navigate]);

  useEffect(() => {
    setCoords(approxForCity(city));
  }, [city]);

  const create = useMutation({
    mutationFn: async (payload: MarketplaceAdInput) => {
      if (!token) throw new Error("Brak tokenu");
      return createMarketplaceAd(token, payload);
    },
    onSuccess: (ad) => {
      setCreatedAdId(ad.id);
      setStep("success");
    },
    onError: (err: Error) => toast.error(err.message),
  });

  const selectedPlanDetails = useMemo(() => plans.find((plan) => plan.id === selectedPlan) ?? plans[0], [selectedPlan]);

  const handleFiles = async (event: ChangeEvent<HTMLInputElement>) => {
    if (!event.target.files?.length) return;
    try {
      const dataUrls = await filesToDataUrls(event.target.files);
      setImages((current) => [...current, ...dataUrls].slice(0, 10));
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Nie udało się dodać zdjęć.");
    } finally {
      event.target.value = "";
    }
  };

  const getGps = () => {
    if (!navigator.geolocation) return toast.error("Przeglądarka nie wspiera GPS.");
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        const approx = anonymizeCoords(pos.coords.latitude, pos.coords.longitude);
        setCoords(approx);
        toast.success("Pobrano przybliżoną lokalizację. Nie zapisujemy dokładnego adresu.");
      },
      () => toast.error("Nie udało się pobrać GPS.")
    );
  };

  const buildPayload = (): MarketplaceAdInput | null => {
    if (!title || !description || !city || !categoryId) {
      toast.error("Uzupełnij wymagane pola.");
      return null;
    }
    const tagList = tags
      .split(/[\s,]+/)
      .map((tag) => tag.trim())
      .filter(Boolean)
      .map((tag) => (tag.startsWith("#") ? tag : `#${tag}`));

    return {
      title,
      description,
      price: Number(price || 0),
      isNegotiable,
      condition: type === "COMMUNITY" ? "NOT_APPLICABLE" : condition,
      city,
      lat: coords.lat,
      lng: coords.lng,
      categoryId,
      subcategory: subcategory || undefined,
      type,
      videoUrl: videoUrl || undefined,
      pickupPersonal,
      shippingAvailable,
      tags: tagList,
      images,
    };
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    const payload = buildPayload();
    if (!payload) return;
    setDraft(payload);
    setStep("promotion");
    window.scrollTo({ top: 0, behavior: "smooth" });
  };

  const publish = () => {
    if (!draft) return;
    if (selectedPlan !== "NONE" && paymentMethod === "blik" && paymentCode.trim().length < 6) {
      toast.error("Wpisz 6-cyfrowy kod BLIK, aby zasymulować płatność.");
      return;
    }
    create.mutate({
      ...draft,
      promotionPlan: selectedPlan === "NONE" ? undefined : selectedPlan,
      paymentRef: selectedPlan === "NONE" ? undefined : `mock-${paymentMethod}-${Date.now()}`,
    });
  };

  if (step === "success") {
    return (
      <div className="min-h-screen bg-background">
        <SEOHead title="Ogłoszenie dodane" description="Ogłoszenie zostało opublikowane." />
        <Header />
        <main className="container max-w-3xl py-12">
          <div className="rounded-[2rem] border bg-card p-8 text-center shadow-xl">
            <CheckCircle className="mx-auto mb-4 h-16 w-16 text-emerald-600" />
            <h1 className="text-3xl font-black">Ogłoszenie zostało dodane</h1>
            <p className="mt-2 text-muted-foreground">
              Twoje ogłoszenie jest już widoczne w portalu. {selectedPlan !== "NONE" && "Wyróżnienie zostało aktywowane po płatności testowej."}
            </p>
            <div className="mt-6 flex flex-col justify-center gap-3 sm:flex-row">
              {createdAdId && <Button asChild><Link to={`/ads/${createdAdId}`}>Zobacz ogłoszenie</Link></Button>}
              <Button variant="outline" asChild><Link to="/user/marketplace">Moje ogłoszenia</Link></Button>
            </div>
          </div>
        </main>
        <Footer />
      </div>
    );
  }

  if (step === "promotion") {
    return (
      <div className="min-h-screen bg-background">
        <SEOHead title="Promuj ogłoszenie" description="Wybierz wyróżnienie ogłoszenia." />
        <Header />
        <main className="container max-w-5xl py-8">
          <div className="rounded-[2rem] border bg-card p-6 shadow-xl md:p-10">
            <p className="text-xs font-black uppercase tracking-widest text-primary">Krok 2 z 3</p>
            <h1 className="mt-2 text-3xl font-black">Wyróżnij ogłoszenie</h1>
            <p className="mt-2 text-muted-foreground">Tak jak w OLX: po wpisaniu danych możesz wybrać promocję albo opublikować bez wyróżnienia.</p>

            <div className="mt-6 grid gap-4 md:grid-cols-3">
              {plans.map((plan) => (
                <button key={plan.id} type="button" onClick={() => setSelectedPlan(plan.id)} className={`rounded-3xl border p-5 text-left transition ${selectedPlan === plan.id ? "border-primary bg-primary text-primary-foreground shadow-lg" : "bg-background hover:bg-accent"}`}>
                  <Sparkles className="mb-3 h-6 w-6" />
                  <h2 className="font-black">{plan.title}</h2>
                  <p className="mt-1 text-2xl font-black">{plan.price}</p>
                  <p className="mt-2 text-sm opacity-80">{plan.desc}</p>
                </button>
              ))}
            </div>

            {selectedPlan !== "NONE" && (
              <div className="mt-6 rounded-3xl border bg-muted/30 p-5">
                <h2 className="mb-3 flex items-center gap-2 font-black"><CreditCard className="h-5 w-5 text-primary" /> Bramka płatności testowej</h2>
                <div className="grid gap-4 md:grid-cols-3">
                  <Select value={paymentMethod} onValueChange={setPaymentMethod}>
                    <SelectTrigger><SelectValue /></SelectTrigger>
                    <SelectContent>
                      <SelectItem value="blik">BLIK</SelectItem>
                      <SelectItem value="card">Karta płatnicza</SelectItem>
                      <SelectItem value="transfer">Szybki przelew</SelectItem>
                    </SelectContent>
                  </Select>
                  <Input value={paymentCode} onChange={(e) => setPaymentCode(e.target.value)} placeholder={paymentMethod === "blik" ? "Kod BLIK 123456" : "Dane płatności testowej"} />
                  <div className="rounded-xl bg-background p-3 text-sm"><b>Do zapłaty:</b> {selectedPlanDetails.price}</div>
                </div>
                <p className="mt-2 text-xs text-muted-foreground">To integracja bramki w trybie testowym — nie pobieramy realnych środków.</p>
              </div>
            )}

            <div className="mt-8 flex flex-col justify-end gap-3 sm:flex-row">
              <Button variant="outline" onClick={() => setStep("form")}>Wróć do edycji</Button>
              <Button size="lg" disabled={create.isPending} onClick={publish} className="rounded-2xl">
                {create.isPending ? "Publikowanie…" : selectedPlan === "NONE" ? "Opublikuj bez wyróżnienia" : "Zapłać i opublikuj"}
              </Button>
            </div>
          </div>
        </main>
        <Footer />
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-background">
      <SEOHead title="Dodaj ogłoszenie" description="Dodaj ofertę do lokalnego marketplace." />
      <Header />
      <main className="container max-w-5xl py-8">
        <div className="overflow-hidden rounded-[2rem] border bg-card shadow-xl">
          <div className="bg-gradient-to-r from-slate-950 to-primary p-8 text-primary-foreground">
            <div className="flex items-center justify-between gap-4">
              <div>
                <p className="text-xs font-black uppercase tracking-widest text-white/70">Krok 1 z 3 · Dane ogłoszenia</p>
                <h1 className="mt-2 text-3xl font-black">Opublikuj w swojej okolicy</h1>
                <p className="mt-2 text-sm text-white/75">Dodaj zdjęcia z dysku, ustaw przybliżoną lokalizację i przejdź do promocji.</p>
              </div>
              <PlusCircle className="hidden h-12 w-12 md:block" />
            </div>
          </div>

          <form onSubmit={submit} className="space-y-8 p-6 md:p-10">
            <section className="rounded-3xl border bg-muted/30 p-5">
              <Label className="text-xs font-black uppercase tracking-wide">Wybierz sekcję</Label>
              <div className="mt-3 grid gap-3 md:grid-cols-3">
                {[
                  ["SELL", "Sprzedam / wymienię", "Przedmioty, pojazdy, usługi"],
                  ["BUY", "Kupię / poszukuję", "Zlecenia i potrzeby"],
                  ["COMMUNITY", "Grzecznościowe", "Zguby, zaginięcia, akcje sąsiedzkie"],
                ].map(([id, label, desc]) => (
                  <button key={id} type="button" onClick={() => setType(id as MarketplaceAdType)} className={`rounded-2xl border p-4 text-left transition ${type === id ? "border-primary bg-primary text-primary-foreground shadow" : "bg-background hover:bg-accent"}`}>
                    <b>{label}</b><br /><span className="text-xs opacity-75">{desc}</span>
                  </button>
                ))}
              </div>
            </section>

            <section className="grid gap-5 md:grid-cols-2">
              <div className="md:col-span-2 space-y-2"><Label>Tytuł *</Label><Input value={title} onChange={(e) => setTitle(e.target.value)} maxLength={120} placeholder="np. Zaginął pies, sprzedam rower, szukam pracy" required /></div>
              <div className="space-y-2"><Label>Kategoria *</Label><Select value={categoryId} onValueChange={setCategoryId} required><SelectTrigger><SelectValue placeholder="Wybierz kategorię" /></SelectTrigger><SelectContent>{categories.map((cat) => <SelectItem key={cat.id} value={cat.id}>{cat.name}</SelectItem>)}</SelectContent></Select></div>
              <div className="space-y-2"><Label>Podkategoria</Label><Input value={subcategory} onChange={(e) => setSubcategory(e.target.value)} placeholder="np. Praca, zaginione zwierzę, wymiana" /></div>
              <div className="space-y-2"><Label>{type === "COMMUNITY" ? "Nagroda / budżet" : "Cena PLN *"}</Label><Input type="number" min="0" value={price} onChange={(e) => setPrice(e.target.value)} required /></div>
              <div className="flex items-center gap-3 rounded-2xl border p-4"><Checkbox checked={isNegotiable} onCheckedChange={(checked) => setIsNegotiable(Boolean(checked))} /><div><Label>Możliwość negocjacji</Label><p className="text-xs text-muted-foreground">Kupujący zobaczy odznakę „do negocjacji”.</p></div></div>
              {type !== "COMMUNITY" && <div className="md:col-span-2 space-y-2"><Label>Stan produktu</Label><Select value={condition} onValueChange={(value) => setCondition(value as MarketplaceCondition)}><SelectTrigger><SelectValue /></SelectTrigger><SelectContent><SelectItem value="NEW">Nowy</SelectItem><SelectItem value="USED_LIKE_NEW">Używany – jak nowy</SelectItem><SelectItem value="USED_GOOD">Używany – bardzo dobry</SelectItem><SelectItem value="USED_FAIR">Używany – dostateczny</SelectItem><SelectItem value="DAMAGED">Uszkodzony</SelectItem></SelectContent></Select></div>}
              <div className="md:col-span-2 space-y-2"><Label>Opis *</Label><Textarea rows={7} value={description} onChange={(e) => setDescription(e.target.value)} minLength={20} placeholder="Opisz szczegóły, stan, sposób odbioru i warunki transakcji…" required /></div>
            </section>

            <section className="space-y-4 rounded-3xl border p-5">
              <h2 className="flex items-center gap-2 font-black"><MapPin className="h-5 w-5 text-primary" /> Przybliżona lokalizacja</h2>
              <div className="grid gap-4 md:grid-cols-[1fr_auto]">
                <Input value={city} onChange={(e) => setCity(e.target.value)} placeholder="Miejscowość" required />
                <Button type="button" variant="outline" onClick={getGps}>Zezwól na lokalizację</Button>
              </div>
              <MarketplaceApproxLocationMap coords={coords} onChange={setCoords} />
            </section>

            <section className="space-y-4 rounded-3xl border p-5">
              <h2 className="flex items-center gap-2 font-black"><Truck className="h-5 w-5 text-primary" /> Odbiór i dostawa</h2>
              <div className="grid gap-3 md:grid-cols-2">
                <label className="flex cursor-pointer items-center gap-3 rounded-2xl border p-4"><Checkbox checked={pickupPersonal} onCheckedChange={(checked) => setPickupPersonal(Boolean(checked))} /> Odbiór osobisty</label>
                <label className="flex cursor-pointer items-center gap-3 rounded-2xl border p-4"><Checkbox checked={shippingAvailable} onCheckedChange={(checked) => setShippingAvailable(Boolean(checked))} /> Wysyłka / paczkomat</label>
              </div>
            </section>

            <section className="space-y-4 rounded-3xl border p-5">
              <h2 className="flex items-center gap-2 font-black"><Camera className="h-5 w-5 text-primary" /> Zdjęcia z dysku ({images.length}/10)</h2>
              <Input type="file" accept="image/png,image/jpeg,image/webp" multiple onChange={handleFiles} />
              <p className="text-xs text-muted-foreground">Nie dodajemy zdjęć przez URL. Dla prywatności i bezpieczeństwa wybierz pliki z urządzenia.</p>
              <div className="grid grid-cols-2 gap-3 md:grid-cols-5">
                {images.map((url, index) => <div key={`${url}-${index}`} className="relative aspect-square overflow-hidden rounded-2xl border bg-muted"><img src={url} alt="Podgląd" className="h-full w-full object-cover" />{index === 0 && <span className="absolute left-2 top-2 rounded bg-primary px-2 py-0.5 text-[10px] font-bold text-primary-foreground">OKŁADKA</span>}<button type="button" className="absolute right-2 top-2 rounded-full bg-red-600 p-1.5 text-white" onClick={() => setImages(images.filter((_, i) => i !== index))}><Trash2 className="h-3.5 w-3.5" /></button></div>)}
              </div>
              <Input type="url" value={videoUrl} onChange={(e) => setVideoUrl(e.target.value)} placeholder="URL filmu YouTube/Vimeo/MP4 (opcjonalnie)" />
            </section>

            <section className="rounded-3xl border bg-primary/5 p-5"><h2 className="mb-2 flex items-center gap-2 font-black"><Tag className="h-5 w-5 text-primary" /> Tagi</h2><p className="mb-3 flex items-center gap-2 text-sm text-muted-foreground"><Sparkles className="h-4 w-4" /> System wygeneruje też tagi automatycznie na podstawie tytułu i kategorii.</p><Input value={tags} onChange={(e) => setTags(e.target.value)} placeholder="#rower #okazja #bilgoraj" /></section>

            <div className="flex flex-col justify-end gap-3 border-t pt-6 md:flex-row">
              <Button type="button" variant="outline" onClick={() => navigate(-1)}>Anuluj</Button>
              <Button type="submit" size="lg" className="gap-2 rounded-2xl"><ShieldCheck className="h-5 w-5" /> Dalej: promowanie</Button>
            </div>
          </form>
        </div>
      </main>
      <Footer />
    </div>
  );
}
