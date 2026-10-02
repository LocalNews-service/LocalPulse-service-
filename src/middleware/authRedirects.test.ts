import { describe, it, expect } from "vitest";
import {
  getPostLoginPath,
  getLoginUrl,
  isApiSessionToken,
  isSafeRedirect,
  resolveLegacyCmsPath,
} from "./authRedirects";

describe("authRedirects", () => {
  describe("isApiSessionToken", () => {
    it("akceptuje token z API", () => {
      expect(isApiSessionToken(`lp_${"b".repeat(32)}`)).toBe(true);
    });

    it("odrzuca mocki i placeholdery", () => {
      expect(isApiSessionToken("lp_mock_123")).toBe(false);
      expect(isApiSessionToken("lp_restored_abc")).toBe(false);
      expect(isApiSessionToken(null)).toBe(false);
    });
  });

  describe("isSafeRedirect", () => {
    it("akceptuje ścieżki wewnętrzne", () => {
      expect(isSafeRedirect("/user")).toBe(true);
      expect(isSafeRedirect("/user/new")).toBe(true);
    });

    it("odrzuca open redirect i /login", () => {
      expect(isSafeRedirect("//evil.com")).toBe(false);
      expect(isSafeRedirect("https://evil.com")).toBe(false);
      expect(isSafeRedirect("/login")).toBe(false);
      expect(isSafeRedirect("/login?mode=register")).toBe(false);
    });
  });

  describe("getPostLoginPath", () => {
    it("kieruje usera na /user", () => {
      expect(getPostLoginPath("user")).toBe("/user");
    });

    it("kieruje redaktora na /editor", () => {
      expect(getPostLoginPath("editor")).toBe("/editor");
    });

    it("używa bezpiecznego redirect", () => {
      expect(getPostLoginPath("user", "/user/new")).toBe("/user/new");
    });

    it("ignoruje niebezpieczny redirect", () => {
      expect(getPostLoginPath("user", "//evil.com")).toBe("/user");
    });
  });

  describe("getLoginUrl", () => {
    it("buduje URL logowania", () => {
      expect(getLoginUrl()).toBe("/login?mode=login");
    });

    it("dodaje tryb rejestracji i redirect", () => {
      const url = getLoginUrl({ mode: "register", redirect: "/user/new" });
      expect(url).toContain("mode=register");
      expect(url).toContain("redirect=%2Fuser%2Fnew");
    });
  });

  describe("resolveLegacyCmsPath", () => {
    it("mapuje /usercms na /user", () => {
      expect(resolveLegacyCmsPath("/usercms")).toBe("/user");
      expect(resolveLegacyCmsPath("/usercms/new")).toBe("/user/new");
    });

    it("mapuje /editorcms na /editor", () => {
      expect(resolveLegacyCmsPath("/editorcms")).toBe("/editor");
    });
  });
});
