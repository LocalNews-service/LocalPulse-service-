import type { MarketplaceAdType } from "@/types";

const TYPE_LABELS: Record<string, string> = {
  SELL: "Sprzedam",
  BUY: "Kupię",
  COMMUNITY: "Społeczność",
  SERVICE: "Usługa",
  JOB: "Praca",
};

export function getMarketplaceTypeLabel(type: MarketplaceAdType | string): string {
  return TYPE_LABELS[type] ?? type;
}

export function formatMarketplacePrice(price: number | null | undefined): string {
  if (price === null || price === undefined || price === 0) return "Za darmo";
  return `${price.toLocaleString("pl-PL")} zł`;
}
