import { Link } from "react-router-dom";
import {
  Building2,
  Camera,
  Cloud,
  Flower2,
  Megaphone,
  Newspaper,
  Palette,
  Trophy,
  type LucideIcon,
} from "lucide-react";
import type { PortalBlockDto } from "@/Api/service/portal.service";
import TrendingSection from "@/components/TrendingSection";
import LiveFeed from "@/components/LiveFeed";
import pl from "@/i18n/pl";

const ICONS: Record<string, LucideIcon> = {
  newspaper: Newspaper,
  trophy: Trophy,
  palette: Palette,
  megaphone: Megaphone,
  building: Building2,
  cloud: Cloud,
  flower: Flower2,
  camera: Camera,
};

function NavLinkBlock({ block }: { block: PortalBlockDto }) {
  const Icon = block.iconKey ? ICONS[block.iconKey] : Newspaper;
  const content = (
    <>
      <Icon className="h-4 w-4 shrink-0 text-primary" />
      <span className="font-medium">{block.label}</span>
    </>
  );

  if (block.href?.startsWith("/")) {
    return (
      <Link
        to={block.href}
        className="flex items-center gap-3 rounded-lg px-3 py-2 text-sm hover:bg-muted transition-colors"
      >
        {content}
      </Link>
    );
  }

  return (
    <a
      href={block.href ?? "#"}
      className="flex items-center gap-3 rounded-lg px-3 py-2 text-sm hover:bg-muted transition-colors"
    >
      {content}
    </a>
  );
}

function WeatherWidget({ block }: { block: PortalBlockDto }) {
  const payload = (block.payload ?? {}) as { temp?: string; condition?: string };
  return (
    <div className="rounded-xl border bg-card p-4">
      <h3 className="font-bold text-sm mb-3">{block.title ?? pl.portal.weather}</h3>
      <p className="text-3xl font-black text-primary">{payload.temp ?? "—"}</p>
      <p className="text-sm text-muted-foreground">{payload.condition ?? block.label}</p>
    </div>
  );
}

function EventsWidget({ block }: { block: PortalBlockDto }) {
  const items = ((block.payload ?? {}) as { items?: { date: string; title: string }[] })
    .items ?? [
    { date: "05.06", title: "Dni miasta — koncert na rynku" },
    { date: "12.06", title: "Bieg charytatywny" },
  ];

  return (
    <div className="rounded-xl border bg-card p-4">
      <h3 className="font-bold text-sm mb-3">{block.title ?? pl.portal.events}</h3>
      <ul className="space-y-2 text-sm">
        {items.map((item, i) => (
          <li key={i} className="flex gap-2">
            <span className="font-bold text-primary shrink-0">{item.date}</span>
            <span>{item.title}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

function PollWidget({ block }: { block: PortalBlockDto }) {
  const payload = (block.payload ?? {}) as {
    question?: string;
    options?: string[];
  };
  const options = payload.options ?? ["Tak", "Nie"];

  return (
    <div className="rounded-xl border bg-card p-4">
      <h3 className="font-bold text-sm mb-3">{block.title ?? pl.portal.poll}</h3>
      <p className="text-sm mb-3">{payload.question ?? block.label}</p>
      <div className="space-y-2">
        {options.map((opt) => (
          <label key={opt} className="flex items-center gap-2 text-sm cursor-pointer">
            <input type="radio" name={`poll-${block.id}`} className="accent-primary" />
            {opt}
          </label>
        ))}
      </div>
    </div>
  );
}

function AdBanner({ block }: { block: PortalBlockDto }) {
  return (
    <div className="rounded-xl border border-dashed bg-muted/40 p-6 text-center text-xs text-muted-foreground min-h-[120px] flex items-center justify-center">
      {block.label}
    </div>
  );
}

function MagazineCover({ block }: { block: PortalBlockDto }) {
  const imageUrl = (block.payload as { imageUrl?: string } | null)?.imageUrl;
  return (
    <a
      href={block.href ?? "#"}
      className="block overflow-hidden rounded-xl border bg-card hover:shadow-md transition-shadow"
    >
      {imageUrl ? (
        <img src={imageUrl} alt={block.label} className="w-full h-48 object-cover" />
      ) : (
        <div className="h-48 bg-accent flex items-center justify-center text-sm font-semibold text-accent-foreground">
          {block.label}
        </div>
      )}
      {block.title && (
        <p className="p-3 text-sm font-semibold text-center">{block.title}</p>
      )}
    </a>
  );
}

export function PortalBlockRenderer({ block }: { block: PortalBlockDto }) {
  switch (block.type) {
    case "nav_link":
      return <NavLinkBlock block={block} />;
    case "widget_weather":
      return <WeatherWidget block={block} />;
    case "widget_most_read":
      return <TrendingSection />;
    case "widget_events":
      return <EventsWidget block={block} />;
    case "widget_poll":
      return <PollWidget block={block} />;
    case "ad_banner":
      return <AdBanner block={block} />;
    case "magazine_cover":
      return <MagazineCover block={block} />;
    default:
      return null;
  }
}

export function PortalLeftNav({ blocks }: { blocks: PortalBlockDto[] }) {
  return (
    <nav className="rounded-xl border bg-card p-3 space-y-1">
      <h2 className="px-3 py-2 text-xs font-bold uppercase tracking-wide text-muted-foreground">
        {pl.portal.navTitle}
      </h2>
      {blocks.map((block) => (
        <PortalBlockRenderer key={block.id} block={block} />
      ))}
    </nav>
  );
}

export function PortalRightWidgets({ blocks }: { blocks: PortalBlockDto[] }) {
  return (
    <div className="space-y-6">
      {blocks.map((block) => (
        <PortalBlockRenderer key={block.id} block={block} />
      ))}
      <LiveFeed />
    </div>
  );
}
