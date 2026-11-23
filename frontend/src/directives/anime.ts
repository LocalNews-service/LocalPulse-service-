import anime, { type AnimeParams } from "animejs";
import type { Directive } from "vue";

type AnimePreset = "fade-up" | "fade" | "zoom" | "slide-in" | "stagger-list";

interface AnimeElement extends HTMLElement {
  dataset: DOMStringMap & { animePreset?: AnimePreset; animeDelay?: string };
}

function buildParams(preset: AnimePreset, delay: number): AnimeParams {
  switch (preset) {
    case "fade":
      return { opacity: [0, 1], duration: 600, delay, easing: "easeOutQuad" };
    case "zoom":
      return {
        opacity: [0, 1],
        scale: [0.94, 1],
        duration: 650,
        delay,
        easing: "easeOutCubic",
      };
    case "slide-in":
      return {
        opacity: [0, 1],
        translateX: [-16, 0],
        duration: 500,
        delay,
        easing: "easeOutCubic",
      };
    case "stagger-list":
      return { opacity: [0, 1], translateY: [12, 0], duration: 500, delay, easing: "easeOutQuad" };
    case "fade-up":
    default:
      return {
        opacity: [0, 1],
        translateY: [16, 0],
        duration: 600,
        delay,
        easing: "easeOutCubic",
      };
  }
}

function shouldReduceMotion(): boolean {
  return (
    typeof window !== "undefined" &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches
  );
}

export const vAnime: Directive<AnimeElement, AnimePreset | undefined> = {
  mounted(element, binding) {
    const preset = binding.value ?? "fade-up";
    const delay = Number(element.dataset.animeDelay ?? 0);

    if (shouldReduceMotion()) {
      element.style.opacity = "1";
      return;
    }

    element.style.opacity = "0";

    if (preset === "stagger-list") {
      const children = Array.from(element.children) as HTMLElement[];
      children.forEach((child) => {
        child.style.opacity = "0";
      });
      anime({
        targets: children,
        opacity: [0, 1],
        translateY: [12, 0],
        duration: 500,
        delay: anime.stagger(70, { start: delay }),
        easing: "easeOutQuad",
      });
      element.style.opacity = "1";
      return;
    }

    anime({ ...buildParams(preset, delay), targets: element });
  },
};

export default vAnime;
