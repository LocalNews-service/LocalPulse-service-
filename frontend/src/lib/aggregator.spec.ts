import { describe, expect, it } from "vitest";
import { DESK_DUPLICATE_THRESHOLD, similarTitles } from "./aggregator";

describe("similarTitles", () => {
  it("skleja ten sam tytuł w innej kolejności", () => {
    expect(similarTitles("Pożar w magazynie pod Poznaniem", "Poznaniem pod magazynie pożar")).toBeGreaterThan(0.9);
  });

  it("nie myli różnych tematów", () => {
    expect(similarTitles("Wybory w Krakowie", "Mecz Legii w Warszawie")).toBeLessThan(0.2);
  });

  it("ignoruje krótkie słowa i interpunkcję", () => {
    expect(similarTitles("Nowa droga — otwarcie", "otwarcie nowa droga")).toBe(1);
  });

  it("pusty tytuł nie jest duplikatem", () => {
    expect(similarTitles("", "cokolwiek innego")).toBe(0);
  });

  it("próg dla redakcji jest wysoki", () => {
    expect(DESK_DUPLICATE_THRESHOLD).toBe(0.9);
  });
});
