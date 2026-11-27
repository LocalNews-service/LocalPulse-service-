import { describe, expect, it, vi } from "vitest";
import { mount } from "@vue/test-utils";
import { createMemoryHistory, createRouter } from "vue-router";
import { VueQueryPlugin } from "@tanstack/vue-query";

vi.mock("@/api/search.api", () => ({
  searchAll: vi.fn().mockResolvedValue({
    query: "rower",
    total: 2,
    posts: [],
    ads: [{ id: "1", type: "ad", title: "Rower miejski", subtitle: "Sport", description: "", url: "/ads/1", city: "Kraków" }],
    businesses: [],
    cities: [],
  }),
}));

import SearchResultsView from "@/views/public/SearchResultsView.vue";

async function mountAt(path: string) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/szukaj", component: SearchResultsView },
      { path: "/ads", component: { template: "<div />" } },
      { path: "/katalog-firm", component: { template: "<div />" } },
    ],
  });
  await router.push(path);
  await router.isReady();
  return mount(SearchResultsView, { global: { plugins: [router, VueQueryPlugin] } });
}

describe("SearchResultsView", () => {
  it("shows the phrase in the heading", async () => {
    const wrapper = await mountAt("/szukaj?q=rower");
    expect(wrapper.text()).toContain("Wyniki dla „rower”");
  });

  it("asks for a longer phrase when empty", async () => {
    const wrapper = await mountAt("/szukaj");
    expect(wrapper.text()).toContain("co najmniej 2 znaki");
  });
});
