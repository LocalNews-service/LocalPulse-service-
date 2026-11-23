import { format, formatDistanceToNowStrict, parseISO } from "date-fns";
import { pl as dateFnsPl } from "date-fns/locale";
import pl from "@/i18n/pl";

export function formatPrice(value: number): string {
  return `${new Intl.NumberFormat("pl-PL", { maximumFractionDigits: 0 }).format(value)} zł`;
}

export function formatDateTime(iso: string): string {
  try {
    return format(parseISO(iso), "d MMM yyyy, HH:mm", { locale: dateFnsPl });
  } catch {
    return iso;
  }
}

export function formatDateOnly(iso: string): string {
  try {
    return format(parseISO(iso), "d MMM yyyy", { locale: dateFnsPl });
  } catch {
    return iso;
  }
}

export function relativeTime(iso: string): string {
  const date = typeof iso === "string" ? new Date(iso) : iso;
  const diffMs = Date.now() - date.getTime();
  const minutes = Math.floor(diffMs / 60_000);

  if (minutes < 1) return "teraz";
  if (minutes < 60) return pl.time.minutesAgo(minutes);

  const hours = Math.floor(minutes / 60);
  if (hours < 24) return pl.time.hoursAgo(hours);

  const days = Math.floor(hours / 24);
  if (days < 30) return pl.time.daysAgo(days);

  return formatDistanceToNowStrict(date, { locale: dateFnsPl, addSuffix: true });
}

export function initialsOf(value: string): string {
  return (
    value
      .split(/\s+/)
      .filter(Boolean)
      .map((part) => part[0])
      .join("")
      .slice(0, 2)
      .toUpperCase() || "?"
  );
}

export function clamp(value: number, min: number, max: number): number {
  return Math.min(Math.max(value, min), max);
}
