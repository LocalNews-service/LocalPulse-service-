import { onBeforeUnmount, onMounted } from "vue";
import pl from "@/i18n/pl";

export interface SeoOptions {
  title: string;
  description: string;
  image?: string;
  url?: string;
  type?: string;
}

const DEFAULT_TITLE = `${pl.appName} — ${pl.appTagline}`;

function setMeta(key: string, content: string): void {
  const isProperty = key.startsWith("og:") || key.startsWith("twitter:");
  const selector = isProperty ? `meta[property="${key}"]` : `meta[name="${key}"]`;
  let element = document.querySelector(selector);

  if (!element) {
    element = document.createElement("meta");
    element.setAttribute(isProperty ? "property" : "name", key);
    document.head.appendChild(element);
  }

  element.setAttribute("content", content);
}

export function useSeo(options: SeoOptions): void {
  onMounted(() => {
    const fullTitle = `${options.title} — ${pl.appName}`;
    document.title = fullTitle;

    setMeta("description", options.description);
    setMeta("og:title", fullTitle);
    setMeta("og:description", options.description);
    setMeta("og:type", options.type ?? "article");
    setMeta("twitter:card", "summary_large_image");
    setMeta("twitter:title", fullTitle);
    setMeta("twitter:description", options.description);

    if (options.image) {
      setMeta("og:image", options.image);
      setMeta("twitter:image", options.image);
    }
    if (options.url) {
      setMeta("og:url", `${window.location.origin}${options.url}`);
    }
  });

  onBeforeUnmount(() => {
    document.title = DEFAULT_TITLE;
  });
}
