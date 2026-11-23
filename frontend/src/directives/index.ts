import type { App } from "vue";
import vReveal from "@/directives/anime";

export function registerDirectives(app: App): void {
  app.directive("reveal", vReveal);
}
