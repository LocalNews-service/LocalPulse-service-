import { describe, expect, it } from "vitest";
import { BRAND, CITY_LANDING, cityFromSlug, citySlug } from "@/lib/brand";

describe("brand", () => {
  it("is a country-wide service", () => {
    expect(BRAND.name).toBe("Panorama Kraju");
    expect(BRAND.domain).toBe("https://panoramakraju.pl");
  });

  it("builds ASCII city slugs", () => {
    expect(citySlug("Kraków")).toBe("krakow");
    expect(citySlug("Łódź")).toBe("lodz");
    expect(citySlug("Gdańsk")).toBe("gdansk");
    expect(citySlug("Białystok")).toBe("bialystok");
  });

  it("finds a city by its slug", () => {
    for (const city of CITY_LANDING) {
      expect(cityFromSlug(citySlug(city))).toBe(city);
    }
    expect(cityFromSlug("atlantyda")).toBeUndefined();
  });
});
