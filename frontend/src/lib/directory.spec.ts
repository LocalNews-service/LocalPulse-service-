import { describe, expect, it } from "vitest";
import type { WeekOpeningHours } from "@/api/directory.api";
import { formatHours, isOpenNow, navigationUrl, phoneHref, todayHours } from "@/lib/directory";

function week(open: string, close: string, closed = false): WeekOpeningHours {
  const day = { open, close, closed };
  return {
    monday: day, tuesday: day, wednesday: day, thursday: day,
    friday: day, saturday: day, sunday: day,
  };
}

function at(hour: number, minute: number, day = 1): Date {
  const date = new Date(2025, 4, 12, hour, minute);
  date.setDate(date.getDate() + ((day - date.getDay() + 7) % 7));
  return date;
}

describe("isOpenNow", () => {
  it("rozpoznaje godziny w ciągu dnia", () => {
    const hours = week("09:00", "17:00");
    expect(isOpenNow(hours, at(12, 0))).toBe(true);
    expect(isOpenNow(hours, at(8, 59))).toBe(false);
    expect(isOpenNow(hours, at(17, 0))).toBe(false);
  });

  it("obsługuje przejście przez północ", () => {
    const hours = week("22:00", "02:00");
    expect(isOpenNow(hours, at(23, 30))).toBe(true);
    expect(isOpenNow(hours, at(1, 0))).toBe(true);
    expect(isOpenNow(hours, at(3, 0))).toBe(false);
  });

  it("traktuje brak godzin jako otwarte", () => {
    expect(isOpenNow(null, at(12, 0))).toBe(true);
  });

  it("dzień zamknięty nigdy nie jest otwarty", () => {
    expect(isOpenNow(week("09:00", "17:00", true), at(12, 0))).toBe(false);
  });
});

describe("todayHours", () => {
  it("opisuje dzisiejszy dzień", () => {
    expect(todayHours(week("09:00", "17:00"), at(12, 0))).toEqual({ label: "Dziś 09:00–17:00", open: true });
    expect(todayHours(week("09:00", "17:00", true), at(12, 0)).label).toBe("Dziś zamknięte");
    expect(todayHours(null, at(12, 0)).label).toBe("Godziny niepodane");
  });
});

describe("formatHours", () => {
  it("zwraca godziny tygodnia", () => {
    expect(formatHours(week("08:00", "16:00"))).toBe("08:00–16:00");
    expect(formatHours(week("08:00", "16:00", true))).toBe("Zamknięte");
  });
});

describe("navigationUrl", () => {
  it("używa współrzędnych, gdy są znane", () => {
    expect(navigationUrl(50.5, 22.7, "Rynek 1")).toContain("50.5%2C22.7");
  });

  it("spada do adresu bez współrzędnych", () => {
    expect(navigationUrl(null, null, "Rynek 1")).toContain("Rynek%201");
  });
});

describe("phoneHref", () => {
  it("czyści numer do tel:", () => {
    expect(phoneHref("+48 123 456 789")).toBe("tel:+48123456789");
    expect(phoneHref("12")).toBeNull();
    expect(phoneHref(null)).toBeNull();
  });
});
