import { beforeEach, describe, expect, it } from "vitest";
import { clearDraft, draftCompleteness, emptyDraft, readDraft } from "@/lib/ad-draft";

const STORAGE_KEY = "pk-ad-draft";

describe("ad draft", () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it("liczy kompletność formularza", () => {
    const draft = { ...emptyDraft(), title: "Rower", city: "Biłgoraj", contactPhone: "600100200" };
    expect(draftCompleteness(draft)).toBe(50);
  });

  it("czyta zapisany szkic", () => {
    const draft = { ...emptyDraft(), title: "Rower", savedAt: Date.now(), step: 2 };
    localStorage.setItem(STORAGE_KEY, JSON.stringify(draft));

    const restored = readDraft();
    expect(restored?.title).toBe("Rower");
    expect(restored?.step).toBe(2);
  });

  it("odrzuca stary szkic", () => {
    const draft = { ...emptyDraft(), title: "Rower", savedAt: Date.now() - 1000 * 60 * 60 * 24 * 30 };
    localStorage.setItem(STORAGE_KEY, JSON.stringify(draft));
    expect(readDraft()).toBeNull();
  });

  it("odrzuca uszkodzony szkic i czyści magazyn", () => {
    localStorage.setItem(STORAGE_KEY, "{nie-json");
    expect(readDraft()).toBeNull();
    expect(localStorage.getItem(STORAGE_KEY)).toBeNull();
  });

  it("czyści szkic", () => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({ ...emptyDraft(), savedAt: Date.now() }));
    clearDraft();
    expect(readDraft()).toBeNull();
  });
});
