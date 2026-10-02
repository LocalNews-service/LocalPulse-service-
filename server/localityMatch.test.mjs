import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { detectLocalityIds, slugify } from "./lib/localityMatch.mjs";

describe("localityMatch", () => {
  const localities = [
    { id: "1", slug: "bilgoraj", label: "Biłgoraj", aliases: ["Bilgoraj"] },
    { id: "2", slug: "goraj", label: "Goraj", aliases: [] },
  ];

  it("slugify usuwa polskie znaki", () => {
    assert.equal(slugify("Biłgoraj"), "bilgoraj");
  });

  it("wykrywa Biłgoraj w polu location", () => {
    const ids = detectLocalityIds("Wypadek na DK19 w Biłgoraju", localities);
    assert.ok(ids.includes("1"));
  });

  it("nie myli Goraj z Biłgoraj", () => {
    const ids = detectLocalityIds("Sprawa w Biłgoraju", localities);
    assert.ok(ids.includes("1"));
    assert.equal(ids.includes("2"), false);
  });
});
