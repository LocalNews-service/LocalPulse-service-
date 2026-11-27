import { describe, expect, it } from "vitest";
import { mount } from "@vue/test-utils";
import { createPinia, setActivePinia } from "pinia";
import { createMemoryHistory, createRouter } from "vue-router";
import AuthView from "@/views/auth/AuthView.vue";

const Stub = { template: "<div />" };

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/login", name: "login", component: AuthView },
      { path: "/register", name: "register", component: AuthView },
      { path: "/", name: "home", component: Stub },
    ],
  });
}

async function mountAt(path: string) {
  setActivePinia(createPinia());
  const router = makeRouter();
  await router.push(path);
  await router.isReady();
  const wrapper = mount(AuthView, { global: { plugins: [router] } });
  return { wrapper, router };
}

describe("AuthView", () => {
  it("shows the login form at /login", async () => {
    const { wrapper } = await mountAt("/login");
    expect(wrapper.text()).toContain("Zaloguj się");
    expect(wrapper.text()).not.toContain("Utwórz konto");
  });

  it("shows the registration form at /register", async () => {
    const { wrapper } = await mountAt("/register");
    expect(wrapper.text()).toContain("Utwórz konto");
    expect(wrapper.find('input[type="checkbox"]').exists()).toBe(true);
  });

  it("links the two forms to each other", async () => {
    const { wrapper } = await mountAt("/login");
    const switchLink = wrapper.findAll("a").find((link) => link.attributes("to") === "/register");
    expect(switchLink, wrapper.html()).toBeDefined();
    expect(switchLink?.text()).toContain("rejestracja");
  });
});
