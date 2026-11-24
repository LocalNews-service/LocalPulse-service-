import { getMarketplaceTypeLabel } from "@/lib/marketplace";
import type {
  MarketplaceAdStatus,
  MarketplaceAdType,
  MarketplaceCondition,
  MarketplaceReportReason,
} from "@/types";

export const AD_TYPE_OPTIONS: { value: MarketplaceAdType; label: string; description: string }[] = [
  { value: "SELL", label: "Sprzedam / wymienię", description: "Przedmioty, pojazdy, usługi" },
  { value: "BUY", label: "Kupię / poszukuję", description: "Zlecenia i potrzeby" },
  { value: "COMMUNITY", label: "Grzecznościowe", description: "Zguby, zaginięcia, akcje sąsiedzkie" },
];

export const CONDITION_OPTIONS: { value: MarketplaceCondition; label: string }[] = [
  { value: "NEW", label: "Nowy" },
  { value: "USED_LIKE_NEW", label: "Używany – jak nowy" },
  { value: "USED_GOOD", label: "Używany – bardzo dobry" },
  { value: "USED_FAIR", label: "Używany – dostateczny" },
  { value: "DAMAGED", label: "Uszkodzony" },
  { value: "NOT_APPLICABLE", label: "Nie dotyczy" },
];

export const STATUS_OPTIONS: { value: MarketplaceAdStatus; label: string }[] = [
  { value: "ACTIVE", label: "Aktywne" },
  { value: "RESERVED", label: "Zarezerwowane" },
  { value: "SOLD", label: "Sprzedane" },
  { value: "HIDDEN", label: "Ukryte" },
];

export const SORT_OPTIONS = [
  { value: "newest", label: "Najnowsze" },
  { value: "cheapest", label: "Najtańsze" },
  { value: "most_expensive", label: "Najdroższe" },
  { value: "views", label: "Najpopularniejsze" },
];

export const REPORT_REASON_OPTIONS: { value: MarketplaceReportReason; label: string }[] = [
  { value: "SPAM", label: "Spam lub reklama" },
  { value: "FRAUD", label: "Oszustwo" },
  { value: "ILLEGAL_CONTENT", label: "Treść niezgodna z prawem" },
  { value: "DUPLICATE", label: "Duplikat ogłoszenia" },
];

export const PROMOTION_PLANS = [
  { id: "NONE", title: "Bez wyróżnienia", price: "0 zł", description: "Ogłoszenie widoczne standardowo." },
  { id: "PROMO_7D", title: "Wyróżnienie 7 dni", price: "19 zł", description: "Ramka i wyższa pozycja przez tydzień." },
  { id: "VIP_30D", title: "VIP 30 dni", price: "49 zł", description: "Najwyższy priorytet przez miesiąc." },
] as const;

export const AD_TAG_LIMIT = 12;
export const AD_IMAGE_LIMIT = 10;
export const AD_IMAGE_MAX_BYTES = 900_000;
export const AD_PAGE_SIZE = 24;

const CONDITION_LABELS: Record<string, string> = {
  NEW: "Nowy",
  USED_LIKE_NEW: "Jak nowy",
  USED_GOOD: "Bardzo dobry",
  USED_FAIR: "Dostateczny",
  DAMAGED: "Uszkodzony",
  NOT_APPLICABLE: "Nie dotyczy",
};

const STATUS_LABELS: Record<string, string> = {
  ACTIVE: "Aktywne",
  RESERVED: "Zarezerwowane",
  SOLD: "Sprzedane",
  HIDDEN: "Ukryte",
};

const REPORT_REASON_LABELS: Record<string, string> = {
  SPAM: "Spam",
  FRAUD: "Oszustwo",
  ILLEGAL_CONTENT: "Treść niezgodna z prawem",
  DUPLICATE: "Duplikat",
};

const REPORT_STATUS_LABELS: Record<string, string> = {
  PENDING: "Oczekuje",
  RESOLVED: "Rozwiązane",
  DISMISSED: "Oddalone",
};

export function adTypeLabel(type: string): string {
  return getMarketplaceTypeLabel(type);
}

export function conditionLabel(condition?: string | null): string {
  if (!condition) return "Nie dotyczy";
  return CONDITION_LABELS[condition] ?? condition;
}

export function adStatusLabel(status: string): string {
  return STATUS_LABELS[status] ?? status;
}

export function reportReasonLabel(reason: string): string {
  return REPORT_REASON_LABELS[reason] ?? reason;
}

export function reportStatusLabel(status: string): string {
  return REPORT_STATUS_LABELS[status] ?? status;
}

export function formatAdPrice(price: number | null | undefined): string {
  if (price === null || price === undefined || price === 0) return "Za darmo";
  return `${new Intl.NumberFormat("pl-PL", { maximumFractionDigits: 0 }).format(price)} zł`;
}

export function parseTags(input: string): string[] {
  const seen = new Set<string>();
  const tags: string[] = [];

  for (const raw of input.split(/[\s,]+/)) {
    const trimmed = raw.trim().replace(/^#+/, "");
    if (!trimmed || seen.has(trimmed.toLowerCase())) continue;
    seen.add(trimmed.toLowerCase());
    tags.push(trimmed);
    if (tags.length >= AD_TAG_LIMIT) break;
  }
  return tags;
}

export function normalizeTags(tags: string[] | undefined): string[] {
  return parseTags((tags ?? []).join(" "));
}

export async function readImageFiles(files: FileList | File[]): Promise<string[]> {
  const selected = Array.from(files).slice(0, AD_IMAGE_LIMIT);
  return Promise.all(
    selected.map(
      (file) =>
        new Promise<string>((resolve, reject) => {
          if (file.size > AD_IMAGE_MAX_BYTES) {
            reject(new Error(`Plik ${file.name} jest za duży. Maksymalnie ok. 900 KB na zdjęcie.`));
            return;
          }
          if (!file.type.startsWith("image/")) {
            reject(new Error(`Plik ${file.name} nie jest zdjęciem.`));
            return;
          }
          const reader = new FileReader();
          reader.onload = () => resolve(String(reader.result));
          reader.onerror = () => reject(new Error("Nie udało się odczytać zdjęcia."));
          reader.readAsDataURL(file);
        }),
    ),
  );
}

export function isCommunityAd(type: string | null | undefined): boolean {
  return type === "COMMUNITY";
}
