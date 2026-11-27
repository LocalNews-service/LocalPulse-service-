import { onBeforeUnmount, watchEffect, type ComputedRef } from "vue";
import { useRoute } from "vue-router";
import { BRAND } from "@/lib/brand";

type MaybeRef<T> = T | ComputedRef<T>;

export interface SeoOptions {
  title: MaybeRef<string>;
  description: MaybeRef<string>;
  image?: MaybeRef<string | undefined>;
  url?: MaybeRef<string>;
  type?: string;
  jsonLd?: MaybeRef<Record<string, unknown>>;
  noindex?: boolean;
}

function read<T>(value: MaybeRef<T>): T {
  return value instanceof Object && "value" in value ? (value as ComputedRef<T>).value : (value as T);
}

const DEFAULT_TITLE = `${BRAND.name} — ${BRAND.tagline}`;
const DEFAULT_DESCRIPTION = "Wiadomości, ogłoszenia lokalne, katalog firm i wydarzenia z całej Polski.";
const DEFAULT_IMAGE = `${BRAND.domain}/og-default.svg`;
const JSON_LD_ID = "seo-json-ld";

function setMeta(key: string, content: string): void {
  const isProperty = key.startsWith("og:") || key.startsWith("twitter:") || key.startsWith("article:");
  const selector = isProperty ? `meta[property="${key}"]` : `meta[name="${key}"]`;
  let element = document.querySelector(selector);

  if (!element) {
    element = document.createElement("meta");
    element.setAttribute(isProperty ? "property" : "name", key);
    document.head.appendChild(element);
  }

  element.setAttribute("content", content);
}

function setCanonical(href: string): void {
  let link = document.querySelector<HTMLLinkElement>('link[rel="canonical"]');
  if (!link) {
    link = document.createElement("link");
    link.rel = "canonical";
    document.head.appendChild(link);
  }
  link.href = href;
}

function setJsonLd(data: Record<string, unknown> | undefined): void {
  const existing = document.getElementById(JSON_LD_ID);
  if (!data) {
    existing?.remove();
    return;
  }
  const script = (existing as HTMLScriptElement | null) ?? document.createElement("script");
  script.id = JSON_LD_ID;
  script.type = "application/ld+json";
  script.textContent = JSON.stringify({ "@context": "https://schema.org", ...data });
  if (!existing) document.head.appendChild(script);
}

function absolute(path: string): string {
  if (path.startsWith("http")) return path;
  return `${BRAND.domain}${path.startsWith("/") ? path : `/${path}`}`;
}

export function useSeo(options: SeoOptions): void {
  const route = useRoute();

  watchEffect(() => {
    const title = read(options.title);
    const description = read(options.description);
    const fullTitle = title.includes(BRAND.name) ? title : `${title} — ${BRAND.name}`;
    const image = absolute(read(options.image) ?? DEFAULT_IMAGE);
    const url = absolute(read(options.url) ?? route.path);

    document.title = fullTitle;
    setMeta("description", description);
    setMeta("robots", options.noindex ? "noindex, nofollow" : "index, follow, max-image-preview:large");
    setMeta("og:site_name", BRAND.name);
    setMeta("og:locale", "pl_PL");
    setMeta("og:title", fullTitle);
    setMeta("og:description", description);
    setMeta("og:type", options.type ?? "website");
    setMeta("og:url", url);
    setMeta("og:image", image);
    setMeta("og:image:width", "1200");
    setMeta("og:image:height", "630");
    setMeta("twitter:card", "summary_large_image");
    setMeta("twitter:title", fullTitle);
    setMeta("twitter:description", description);
    setMeta("twitter:image", image);
    setCanonical(url);
    setJsonLd(
      (options.jsonLd ? read(options.jsonLd) : undefined) ?? {
        "@type": "WebPage",
        name: fullTitle,
        description,
        url,
        inLanguage: "pl-PL",
        isPartOf: { "@type": "WebSite", name: BRAND.name, url: BRAND.domain },
      },
    );
  });

  onBeforeUnmount(() => {
    document.title = DEFAULT_TITLE;
    setMeta("description", DEFAULT_DESCRIPTION);
  });
}

export function breadcrumbJsonLd(items: { name: string; path: string }[]): Record<string, unknown> {
  return {
    "@type": "BreadcrumbList",
    itemListElement: items.map((item, index) => ({
      "@type": "ListItem",
      position: index + 1,
      name: item.name,
      item: absolute(item.path),
    })),
  };
}

export { DEFAULT_TITLE };
