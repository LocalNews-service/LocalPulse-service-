import { ref, type Ref } from "vue";
import { assignExperiment, trackExperiment } from "@/api/analytics.api";
import { visitorId } from "@/lib/visitor";

const cache = new Map<string, string>();

// assign returns the variant this browser sees for an experiment, and reports
// the exposure once. A failure leaves the page on its default layout.
export async function assign(key: string, fallback: string): Promise<Ref<string>> {
  const cached = cache.get(key);
  if (cached) return ref(cached);

  const variant = ref(fallback);
  try {
    const assignment = await assignExperiment(key, visitorId());
    if (assignment.active && assignment.variant) {
      variant.value = assignment.variant;
      cache.set(key, assignment.variant);
      void trackExperiment(key, visitorId(), assignment.variant, "exposure").catch(() => undefined);
    }
  } catch {
    return variant;
  }
  return variant;
}

// recordClick reports a click on the variant, so the panel can compare CTR.
export function recordClick(key: string): void {
  const variant = cache.get(key);
  if (!variant) return;
  void trackExperiment(key, visitorId(), variant, "click").catch(() => undefined);
}

export function resetCache(): void {
  cache.clear();
}
