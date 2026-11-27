import { describe, expect, it } from "vitest";
import { applicationUrl, currentPagePath, isApplicationRoute } from "@/lib/routes";

describe("isApplicationRoute", () => {
  it.each(["/", "/login", "/register", "/ads", "/ads/new", "/user", "/editor/posts"])(
    "accepts %s",
    (path) => {
      expect(isApplicationRoute(path)).toBe(true);
    },
  );

  it.each(["/ads/8d1f-2c", "/ads/8d1f-2c/edit", "/artykuly/nowy-most", "/user/marketplace", "/api/auth/login"])(
    "handles %s",
    (path) => {
      expect(isApplicationRoute(path)).toBe(!path.startsWith("/api"));
    },
  );

  it("ignores a query string and a trailing slash", () => {
    expect(isApplicationRoute("/login?mode=register")).toBe(true);
    expect(isApplicationRoute("/ads/")).toBe(true);
  });
});

describe("applicationUrl", () => {
  it("keeps the page beside the API prefix", () => {
    expect(applicationUrl("/login", { mode: "register" })).toBe("/login?mode=register");
    expect(applicationUrl("/ads/42")).toBe("/ads/42");
  });

  it("puts the page next to a prefixed API", () => {
    expect(applicationUrl("/login", {}, "/api")).toBe("/login");
    expect(applicationUrl("/login", {}, "/v1/api")).toBe("/v1/login");
  });
});

describe("currentPagePath", () => {
  it("strips the API prefix a proxy may have left in the address", () => {
    expect(currentPagePath({ pathname: "/ads/42" } as Location)).toBe("/ads/42");
    expect(currentPagePath({ pathname: "/api/login" } as Location)).toBe("/login");
    expect(currentPagePath({ pathname: "/" } as Location)).toBe("/");
  });
});
