import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { MapPin, ArrowLeft } from "lucide-react";
import Header from "@/components/Header";
import Footer from "@/components/footer";
import { Button } from "@/components/ui/button";
import { fetchLocalities } from "@/Api/service/editor.service";
import pl from "@/i18n/pl";

const FALLBACK_LOCATIONS = [
  { name: "Biłgoraj", slug: "bilgoraj" },
  { name: "Tereszpol", slug: "tereszpol" },
  { name: "Józefów", slug: "jozefow" },
  { name: "Tarnogród", slug: "tarnogrod" },
  { name: "Turobin", slug: "turobin" },
  { name: "Aleksandrów", slug: "aleksandrow" },
  { name: "Biszcza", slug: "biszcza" },
  { name: "Łukowa", slug: "lukowa" },
  { name: "Goraj", slug: "goraj" },
  { name: "Księżpol", slug: "ksiezpol" },
  { name: "Obsza", slug: "obsza" },
  { name: "Potok Górny", slug: "potok-gorny" },
  { name: "Frampol", slug: "frampol" },
];

export default function CategoriesPage() {
  const { data: localities = [] } = useQuery({
    queryKey: ["localities"],
    queryFn: fetchLocalities,
    retry: false,
  });

  const locations =
    localities.length > 0
      ? localities.map((l) => ({ name: l.label, slug: l.slug }))
      : FALLBACK_LOCATIONS;

  return (
    <div className="min-h-screen bg-background flex flex-col">
      <Header />

      <div className="container py-6 max-w-5xl flex-1">
        <Link
          to="/"
          className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground mb-6"
        >
          <ArrowLeft className="h-4 w-4" />
          {pl.article.back}
        </Link>

        <h1 className="text-2xl md:text-4xl font-black mb-2">{pl.nav.category}</h1>
        <p className="text-sm text-muted-foreground mb-6">
          Wybierz miejscowość — artykuły są przypisywane automatycznie na podstawie
          lokalizacji i treści.
        </p>

        <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-4">
          {locations.map((loc) => (
            <Link key={loc.slug} to={`/kategoria/${loc.slug}`}>
              <div className="group rounded-xl border bg-card p-6 hover:bg-accent/50 transition-all hover:scale-[1.02] cursor-pointer h-full">
                <div className="flex items-center gap-3 mb-2">
                  <div className="h-10 w-10 rounded-lg bg-alert/10 flex items-center justify-center">
                    <MapPin className="h-5 w-5 text-alert" />
                  </div>
                  <h2 className="text-lg font-bold group-hover:text-alert transition-colors">
                    {loc.name}
                  </h2>
                </div>

                <p className="text-sm text-muted-foreground">
                  Najnowsze zdarzenia w {loc.name}
                </p>

                <Button
                  variant="ghost"
                  size="sm"
                  className="mt-4 w-full justify-between"
                >
                  Przejdź
                </Button>
              </div>
            </Link>
          ))}
        </div>
      </div>

      <Footer />
    </div>
  );
}
