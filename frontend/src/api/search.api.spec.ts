import { afterEach, describe, expect, it, vi } from "vitest";
import { searchAll, searchSuggest } from "@/api/search.api";

describe("search api", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("asks the search endpoint with the phrase", async () => {
    const spy = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: () => Promise.resolve({ query: "rower", total: 0, posts: [], ads: [], businesses: [], cities: [] }),
    });
    vi.stubGlobal("fetch", spy);

    await searchAll("rower warszawa");

    expect(spy.mock.calls[0][0]).toBe("/api/search?q=rower+warszawa");
  });

  it("uses the suggest endpoint for hints", async () => {
    const spy = vi.fn().mockResolvedValue({ ok: true, status: 200, json: () => Promise.resolve(["Rower"]) });
    vi.stubGlobal("fetch", spy);

    await searchSuggest("row");

    expect(spy.mock.calls[0][0]).toBe("/api/search/suggest?q=row");
  });
});
