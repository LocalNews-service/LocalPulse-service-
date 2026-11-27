import { createApp } from "vue";
import { createPinia } from "pinia";
import { VueQueryPlugin } from "@tanstack/vue-query";
import App from "./App.vue";
import { router } from "./router";
import { registerDirectives } from "./directives";
import { reportJsError, watchJsErrors } from "./lib/errors";
import "./index.css";

const app = createApp(App);

app.use(createPinia());
app.use(router);
app.use(VueQueryPlugin, {
  queryClientConfig: {
    defaultOptions: {
      queries: {
        retry: 1,
        staleTime: 30_000,
        refetchOnWindowFocus: false,
      },
    },
  },
});

registerDirectives(app);

watchJsErrors();

app.config.errorHandler = (error, _instance, info) => {
  const detail = error instanceof Error ? error : new Error(String(error));
  reportJsError(detail.message, `vue:${info}`, detail.stack ?? "");
};

app.mount("#app");
