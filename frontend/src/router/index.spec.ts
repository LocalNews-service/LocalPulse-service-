import { beforeEach, describe, expect, it, vi } from "vitest";
import { createPinia, setActivePinia } from "pinia";
import { isApplicationRoute } from "@/lib/routes";

vi.mock("@/views/public/HomeView.vue", () => ({ default: { template: "<div />" } }));
vi.mock("@/views/auth/AuthView.vue", () => ({ default: { template: "<div />" } }));
vi.mock("@/views/marketplace/MarketplaceAdsView.vue", () => ({ default: { template: "<div />" } }));

async function loadRouter() {
  vi.resetModules();
  const { router } = await import("@/router");
  return router;
}

describe("router", () => {
  beforeEach(() => {
    setActivePinia(createPinia());
  });

  it("knows the marketplace and the session pages", async () => {
    const router = await loadRouter();
    for (const path of ["/ads", "/ads/new", "/ads/42", "/login", "/register"]) {
      expect(isApplicationRoute(path)).toBe(true);
      expect(router.resolve(path).name, path).not.toBe("not-found");
    }
  });

  it("keeps the old registration alias", async () => {
    const router = await loadRouter();
    expect(router.resolve("/rejestracja").name).toBe("register-alias");
  });
});
