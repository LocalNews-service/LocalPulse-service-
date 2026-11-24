import { describe, expect, it } from "vitest";
import {
  adStatusLabel,
  adTypeLabel,
  conditionLabel,
  formatAdPrice,
  normalizeTags,
  parseTags,
} from "@/lib/ads";
import {
  getEditorLoginUrl,
  getLoginUrl,
  getPostLoginPath,
  isSafeRedirect,
} from "@/lib/auth-redirects";

describe("ads helpers", () => {
  it("formats prices with Polish currency", () => {
    expect(formatAdPrice(0)).toBe("Za darmo");
    expect(formatAdPrice(1500)).toBe("1500 zł");
  });

  it("translates enum values to Polish labels", () => {
    expect(adTypeLabel("SELL")).toBe("Sprzedam");
    expect(adStatusLabel("RESERVED")).toBe("Zarezerwowane");
    expect(conditionLabel(null)).toBe("Nie dotyczy");
  });

  it("parses tags without duplicates and with limit", () => {
    expect(parseTags("rower, #górski  rower Kross")).toEqual(["rower", "górski", "Kross"]);
    expect(normalizeTags(["a", "b", "a"])).toEqual(["a", "b"]);
  });
});

describe("auth redirects", () => {
  it("rejects unsafe redirect targets", () => {
    expect(isSafeRedirect("//evil.test")).toBe(false);
    expect(isSafeRedirect("/login?x=1")).toBe(false);
    expect(isSafeRedirect("/ads")).toBe(true);
  });

  it("builds login urls with redirect and editor flag", () => {
    expect(getLoginUrl({ mode: "login", redirect: "/ads/new" })).toBe(
      "/login?mode=login&redirect=%2Fads%2Fnew",
    );
    expect(getEditorLoginUrl("/editor/posts")).toBe("/login?mode=login&editor=1&redirect=%2Feditor%2Fposts");
  });

  it("resolves post login path by role", () => {
    expect(getPostLoginPath("user")).toBe("/user");
    expect(getPostLoginPath("editor")).toBe("/editor");
    expect(getPostLoginPath("user", "/ads")).toBe("/ads");
  });
});
