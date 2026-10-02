import { Link, useParams } from "react-router-dom";
import PublicPageLayout from "@/components/layout/PublicPageLayout";
import { InfoContent } from "@/components/info/InfoContent";
import { useQuery } from "@tanstack/react-query";
import {
  CLASSIFIEDS_CONTENT,
  SAMPLE_CLASSIFIEDS,
} from "@/content/footerPages";
import { fetchPublicClassifieds } from "@/Api/service/classifieds.service";
import { Button } from "@/components/ui/button";
import pl from "@/i18n/pl";

const TABS = [
  { slug: "", label: "Przegląd", path: "/ogloszenia" },
  { slug: "dodaj", label: "Dodaj", path: "/ogloszenia/dodaj" },
  { slug: "przegladaj", label: "Lista", path: "/ogloszenia/przegladaj" },
  { slug: "wyroznione", label: "Wyróżnione", path: "/ogloszenia/wyroznione" },
];

export default function ClassifiedsPage() {
  const { action } = useParams<{ action?: string }>();
  const key = action && CLASSIFIEDS_CONTENT[action] ? action : "index";
  const content = CLASSIFIEDS_CONTENT[key];

  const { data: liveClassifieds = [] } = useQuery({
    queryKey: ["public-classifieds", key],
    queryFn: () =>
      fetchPublicClassifieds(key === "wyroznione").catch(() => []),
    enabled: key === "przegladaj" || key === "wyroznione" || key === "index",
  });

  const listItems =
    liveClassifieds.length > 0
      ? liveClassifieds.map((c) => ({
          id: c.id,
          title: c.title,
          place: c.location,
          price: c.price ?? "—",
        }))
      : SAMPLE_CLASSIFIEDS;

  return (
    <PublicPageLayout
      title={content.title}
      description={content.description}
      backTo={{ href: "/", label: pl.nav.home }}
    >
      <nav className="flex flex-wrap gap-2 mb-8">
        {TABS.map((tab) => (
          <Button
            key={tab.path}
            variant={key === (tab.slug || "index") ? "default" : "outline"}
            size="sm"
            asChild
          >
            <Link to={tab.path}>{tab.label}</Link>
          </Button>
        ))}
      </nav>

      <InfoContent
        content={content}
        cta={
          key === "dodaj"
            ? { label: "Załóż konto i zgłoś", href: "/login?mode=register" }
            : undefined
        }
      />

      {(key === "przegladaj" || key === "wyroznione" || key === "index") && (
        <div className="mt-10 grid gap-4 sm:grid-cols-2">
          {listItems.map((item, i) => (
            <div
              key={item.id}
              className="rounded-xl border border-primary/10 bg-card p-5 hover:border-primary/30 transition-colors"
            >
              {key === "wyroznione" && i === 0 && (
                <span className="text-[10px] font-bold uppercase tracking-wide text-primary mb-2 block">
                  Promowane
                </span>
              )}
              <h3 className="font-bold text-sm">{item.title}</h3>
              <p className="text-xs text-muted-foreground mt-1">
                {item.place} · {item.price}
              </p>
            </div>
          ))}
        </div>
      )}
    </PublicPageLayout>
  );
}
