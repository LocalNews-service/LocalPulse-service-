import { Link, useParams } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { ArrowLeft, MapPin } from "lucide-react";
import Header from "@/components/Header";
import Footer from "@/components/footer";
import IncidentCard from "@/components/IncidentCard";
import CategoryFilter from "@/components/CategoryFilter";
import SEOHead from "@/components/SEOHead";
import { Button } from "@/components/ui/button";
import {
  fetchCategories,
  fetchLocality,
  fetchPublicPosts,
} from "@/Api/service/editor.service";
import pl from "@/i18n/pl";

export default function CategoryPage() {
  const { slug = "" } = useParams<{ slug: string }>();

  const { data: categories = [] } = useQuery({
    queryKey: ["categories"],
    queryFn: fetchCategories,
  });

  const {
    data: locality,
    isError: localityError,
    isFetched: localityFetched,
  } = useQuery({
    queryKey: ["locality", slug],
    queryFn: () => fetchLocality(slug),
    retry: false,
  });

  const incidentCategory = categories.find(
    (c) => c.id !== "all" && c.slug === slug
  );

  const isLocality = Boolean(locality);
  const isIncidentCategory =
    Boolean(incidentCategory) && localityFetched && localityError;
  const isKnown = isLocality || isIncidentCategory;
  const show404 = localityFetched && !isLocality && !isIncidentCategory;
  const isResolving = !localityFetched && !incidentCategory;

  const pageTitle = isLocality
    ? locality!.label
    : isIncidentCategory
      ? incidentCategory!.label
      : slug;

  const { data: posts = [], isLoading } = useQuery({
    queryKey: ["posts", slug, isLocality ? "locality" : "category"],
    queryFn: () =>
      isLocality
        ? fetchPublicPosts({ locality: slug })
        : fetchPublicPosts({ category: incidentCategory!.id }),
    enabled: isKnown,
  });

  const list = posts.map((p) => ({
    ...p,
    timestamp: new Date(p.timestamp),
  }));

  if (isResolving) {
    return (
      <div className="min-h-screen bg-background flex flex-col">
        <Header />
        <main className="container py-16 flex-1">
          <p className="text-sm text-muted-foreground">Ładowanie kategorii…</p>
        </main>
        <Footer />
      </div>
    );
  }

  if (show404) {
    return (
      <div className="min-h-screen bg-background flex flex-col">
        <Header />
        <main className="container py-16 text-center flex-1">
          <h1 className="text-2xl font-black mb-4">Nie znaleziono kategorii</h1>
          <p className="text-muted-foreground mb-6">
            Strona /kategoria/{slug} nie istnieje.
          </p>
          <Button asChild>
            <Link to="/categories">{pl.nav.category}</Link>
          </Button>
        </main>
        <Footer />
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-background flex flex-col">
      <SEOHead
        title={`${pageTitle} — ${pl.appName}`}
        description={
          isLocality
            ? `Najnowsze wiadomości i zdarzenia z ${pageTitle} i okolic.`
            : `Artykuły w kategorii ${pageTitle}.`
        }
        type="website"
      />
      <Header />

      <main className="container py-6 flex-1">
        <Link
          to={isLocality ? "/categories" : "/"}
          className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground mb-6"
        >
          <ArrowLeft className="h-4 w-4" />
          {isLocality ? pl.nav.category : pl.nav.home}
        </Link>

        <div className="flex items-center gap-3 mb-6">
          {isLocality && (
            <div className="h-12 w-12 rounded-xl bg-alert/10 flex items-center justify-center">
              <MapPin className="h-6 w-6 text-alert" />
            </div>
          )}
          <div>
            <h1 className="text-2xl md:text-4xl font-black">{pageTitle}</h1>
            <p className="text-sm text-muted-foreground mt-1">
              {isLocality
                ? `Automatycznie przypisane artykuły z tagiem ${pageTitle.toLowerCase()}`
                : `Filtr: ${pageTitle}`}
            </p>
          </div>
        </div>

        {!isLocality && (
          <div className="mb-6">
            <CategoryFilter
              categories={categories}
              selected={incidentCategory!.id}
              onSelect={() => {}}
            />
          </div>
        )}

        <div className="max-w-4xl mx-auto space-y-3">
          {isLoading && (
            <p className="text-sm text-muted-foreground">Ładowanie artykułów…</p>
          )}
          {!isLoading && list.length === 0 && (
            <p className="text-sm text-muted-foreground rounded-xl border bg-card p-8 text-center">
              Brak artykułów w tej kategorii. Nowe posty z lokalizacją lub tagiem „
              {pageTitle}” pojawią się tutaj automatycznie.
            </p>
          )}
          {list.map((incident) => (
            <IncidentCard key={incident.id} incident={incident} />
          ))}
        </div>
      </main>

      <Footer />
    </div>
  );
}
