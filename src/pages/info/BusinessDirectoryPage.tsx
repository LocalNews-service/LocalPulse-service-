import { Link, useParams } from "react-router-dom";
import PublicPageLayout from "@/components/layout/PublicPageLayout";
import { InfoContent } from "@/components/info/InfoContent";
import { useQuery } from "@tanstack/react-query";
import {
  BUSINESS_CONTENT,
  SAMPLE_BUSINESSES,
} from "@/content/footerPages";
import { fetchPublicBusinesses } from "@/Api/service/business.service";
import { Button } from "@/components/ui/button";
import pl from "@/i18n/pl";

const TABS = [
  { slug: "", label: "Przegląd", path: "/katalog-firm" },
  { slug: "dodaj", label: "Dodaj firmę", path: "/katalog-firm/dodaj" },
  { slug: "przegladaj", label: "Lista", path: "/katalog-firm/przegladaj" },
  { slug: "promowane", label: "Promowane", path: "/katalog-firm/promowane" },
];

export default function BusinessDirectoryPage() {
  const { action } = useParams<{ action?: string }>();
  const key = action && BUSINESS_CONTENT[action] ? action : "index";
  const content = BUSINESS_CONTENT[key];

  const { data: liveBusiness = [] } = useQuery({
    queryKey: ["public-business", key],
    queryFn: () =>
      fetchPublicBusinesses(key === "promowane").catch(() => []),
    enabled: key === "przegladaj" || key === "promowane" || key === "index",
  });

  const listItems =
    liveBusiness.length > 0
      ? liveBusiness.map((b) => ({
          id: b.id,
          name: b.name,
          category: b.category,
          place: b.address,
        }))
      : SAMPLE_BUSINESSES;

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
            ? { label: "Napisz do nas", href: "/kontakt" }
            : undefined
        }
      />

      {(key === "przegladaj" || key === "promowane" || key === "index") && (
        <div className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {listItems.map((biz, i) => (
            <div
              key={biz.id}
              className="rounded-xl border border-primary/10 bg-card p-5 hover:border-primary/30 transition-colors"
            >
              {key === "promowane" && i === 0 && (
                <span className="text-[10px] font-bold uppercase tracking-wide text-primary mb-2 block">
                  Partner
                </span>
              )}
              <div className="h-10 w-10 rounded-lg bg-primary/10 flex items-center justify-center text-primary font-bold text-sm mb-3">
                {biz.name.charAt(0)}
              </div>
              <h3 className="font-bold text-sm">{biz.name}</h3>
              <p className="text-xs text-muted-foreground mt-1">
                {biz.category} · {biz.place}
              </p>
            </div>
          ))}
        </div>
      )}
    </PublicPageLayout>
  );
}
