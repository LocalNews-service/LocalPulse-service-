import type { WeekOpeningHours } from "@/api/directory.api";

export const WEEKDAY_KEYS: (keyof WeekOpeningHours)[] = [
  "monday",
  "tuesday",
  "wednesday",
  "thursday",
  "friday",
  "saturday",
  "sunday",
];

export const WEEKDAY_LABELS: Record<keyof WeekOpeningHours, string> = {
  monday: "Poniedziałek",
  tuesday: "Wtorek",
  wednesday: "Środa",
  thursday: "Czwartek",
  friday: "Piątek",
  saturday: "Sobota",
  sunday: "Niedziela",
};

export interface TodayHours {
  label: string;
  open: boolean;
}

function dayIndex(date: Date): number {
  return (date.getDay() + 6) % 7;
}

export function formatHours(hours: WeekOpeningHours): string {
  if (hours.monday.closed && hours.tuesday.closed && hours.wednesday.closed
    && hours.thursday.closed && hours.friday.closed && hours.saturday.closed && hours.sunday.closed) {
    return "Zamknięte";
  }
  return `${hours.monday.open}–${hours.monday.close}`;
}

export function isOpenNow(hours: WeekOpeningHours | null | undefined, now = new Date()): boolean {
  if (!hours) return true;
  const day = hours[WEEKDAY_KEYS[dayIndex(now)]];
  if (!day || day.closed) return false;

  const minutes = now.getHours() * 60 + now.getMinutes();
  const [openHour, openMinute] = day.open.split(":").map(Number);
  const [closeHour, closeMinute] = day.close.split(":").map(Number);
  if ([openHour, openMinute, closeHour, closeMinute].some((value) => Number.isNaN(value))) return false;

  const open = openHour * 60 + openMinute;
  const close = closeHour * 60 + closeMinute;
  return close > open ? minutes >= open && minutes < close : minutes >= open || minutes < close;
}

export function todayHours(hours: WeekOpeningHours | null | undefined, now = new Date()): TodayHours {
  if (!hours) return { label: "Godziny niepodane", open: true };
  const key = WEEKDAY_KEYS[dayIndex(now)];
  const day = hours[key];
  if (!day || day.closed) return { label: "Dziś zamknięte", open: false };
  return { label: `Dziś ${day.open}–${day.close}`, open: isOpenNow(hours, now) };
}

export function navigationUrl(lat?: number | null, lng?: number | null, address = ""): string {
  const query = lat != null && lng != null ? `${lat},${lng}` : address;
  return `https://www.google.com/maps/dir/?api=1&destination=${encodeURIComponent(query)}`;
}

export function phoneHref(phone?: string | null): string | null {
  if (!phone) return null;
  const digits = phone.replace(/[^\d+]/g, "");
  return digits.length >= 7 ? `tel:${digits}` : null;
}

