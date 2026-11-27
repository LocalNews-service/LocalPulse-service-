import { describe, expect, it } from "vitest";
import { clearListState, listOrigin, readListState, saveListState } from "@/lib/list-state";

describe("list state", () => {
  it("zapisuje i odczytuje pozycję listy", () => {
    saveListState("/kategoria/krakow?page=2", 840);
    expect(readListState("/kategoria/krakow?page=2")?.scrollY).toBe(840);
    clearListState("/kategoria/krakow?page=2");
    expect(readListState("/kategoria/krakow?page=2")).toBeNull();
  });

  it("ignoruje uszkodzony zapis", () => {
    sessionStorage.setItem("pk-list-state:/ads", "{zepsute");
    expect(readListState("/ads")).toBeNull();
  });

  it("rozpoznaje adres listy, z którego przyszło się na artykuł", () => {
    const from = { name: "ads", fullPath: "/ads?city=Krak%C3%B3w" } as never;
    expect(listOrigin(from)).toBe("/ads?city=Krak%C3%B3w");
    expect(listOrigin({ name: "article", fullPath: "/artykuly/x" } as never)).toBeNull();
    expect(listOrigin(undefined)).toBeNull();
  });
});
