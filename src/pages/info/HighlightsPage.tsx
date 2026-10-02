import { Link } from "react-router-dom";
import PublicPageLayout from "@/components/layout/PublicPageLayout";
import { InfoContent } from "@/components/info/InfoContent";
import { HIGHLIGHTS_PAGE } from "@/content/footerPages";
import { Calendar, Sparkles } from "lucide-react";
import pl from "@/i18n/pl";

const FEATURED = [
  {
    title: "Dni Miasta Biłgoraj",
    date: "5 czerwca 2026",
    desc: "Koncert na rynku, jarmark i pokazy fajerwerków.",
  },
  {
    title: "Bieg charytatywny",
    date: "12 czerwca 2026",
    desc: "Trasa 5 km i 10 km — start w Tarnogrodzie.",
  },
];

export default function HighlightsPage() {
  return (
    <PublicPageLayout
      title={HIGHLIGHTS_PAGE.title}
      description={HIGHLIGHTS_PAGE.description}
      backTo={{ href: "/", label: pl.nav.home }}
    >
      <InfoContent content={HIGHLIGHTS_PAGE} />

      <div className="mt-10 grid gap-6 md:grid-cols-2">
        {FEATURED.map((event) => (
          <Link
            key={event.title}
            to="/sekcje"
            className="group rounded-xl border border-primary/15 bg-gradient-to-br from-primary/5 to-accent overflow-hidden hover:border-primary/40 transition-all"
          >
            <div className="aspect-[16/9] bg-primary/20 flex items-center justify-center">
              <Calendar className="h-12 w-12 text-primary/50" />
            </div>
            <div className="p-5">
              <div className="flex items-center gap-2 text-xs font-semibold text-primary mb-2">
                <Sparkles className="h-3.5 w-3.5" />
                {event.date}
              </div>
              <h3 className="font-bold group-hover:text-primary transition-colors">
                {event.title}
              </h3>
              <p className="text-sm text-muted-foreground mt-2">{event.desc}</p>
            </div>
          </Link>
        ))}
      </div>
    </PublicPageLayout>
  );
}
