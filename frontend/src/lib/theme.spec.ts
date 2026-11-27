import { readStoredTheme, resolveTheme, applyTheme, writeStoredTheme } from "@/lib/theme";
import { describe, expect, it, beforeEach, vi } from "vitest";

describe("theme", () => {
  beforeEach(() => {
    localStorage.clear();
    document.documentElement.className = "";
    document.head.innerHTML = '<meta name="theme-color" content="#0f2c74" />';
  });

  it("falls back to the system preference when nothing is stored", () => {
    expect(readStoredTheme()).toBe("system");
  });

  it("ignores a stored value that is not a preference", () => {
    localStorage.setItem("pk-theme", "neon");
    expect(readStoredTheme()).toBe("system");
  });

  it("resolves the system preference through matchMedia", () => {
    expect(resolveTheme("system", true)).toBe("dark");
    expect(resolveTheme("system", false)).toBe("light");
    expect(resolveTheme("dark", false)).toBe("dark");
  });

  it("writes the preference and keeps it in a cookie for the first paint", () => {
    writeStoredTheme("dark");
    expect(localStorage.getItem("pk-theme")).toBe("dark");
    expect(document.cookie).toContain("pk-theme=dark");
  });

  it("applies the dark class and the browser chrome colour", () => {
    applyTheme("dark");
    expect(document.documentElement.classList.contains("dark")).toBe(true);
    expect(document.querySelector('meta[name="theme-color"]')?.getAttribute("content")).toBe("#0b1220");

    applyTheme("light");
    expect(document.documentElement.classList.contains("dark")).toBe(false);
    expect(document.querySelector('meta[name="theme-color"]')?.getAttribute("content")).toBe("#0f2c74");
  });

  it("survives a storage that throws", () => {
    const spy = vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("blocked");
    });
    expect(readStoredTheme()).toBe("system");
    spy.mockRestore();
  });
});
