import { onMounted } from "vue";
import { sendVitals, startSession } from "@/api/analytics.api";
import { isConsentGiven, sessionId, visitorId } from "@/lib/visitor";

type MetricName = "LCP" | "CLS" | "INP" | "TTFB" | "FCP";

const THRESHOLDS: Record<MetricName, [number, number]> = {
  LCP: [2500, 4000],
  CLS: [0.1, 0.25],
  INP: [200, 500],
  TTFB: [800, 1800],
  FCP: [1800, 3000],
};

function ratingOf(metric: MetricName, value: number): string {
  const [good, poor] = THRESHOLDS[metric];
  if (value <= good) return "good";
  return value <= poor ? "needs-improvement" : "poor";
}

function deviceType(): string {
  const width = window.innerWidth;
  if (width < 768) return "mobile";
  return width < 1200 ? "tablet" : "desktop";
}

function connection(): string {
  const navigatorWithConnection = navigator as Navigator & { connection?: { effectiveType?: string } };
  return navigatorWithConnection.connection?.effectiveType ?? "";
}

function report(metric: MetricName, value: number): void {
  if (!Number.isFinite(value)) return;

  void sendVitals({
    metric,
    value: Math.round(value * 1000) / 1000,
    rating: ratingOf(metric, value),
    path: window.location.pathname,
    deviceType: deviceType(),
    connection: connection(),
    visitorId: visitorId(),
  }).catch(() => undefined);
}

// Core Web Vitals measured in the reader's own browser; the editor sees the
// p75 per metric. Samples are only sent when the reader allowed analytics.
export function useWebVitals(): void {
  onMounted(() => {
    void startSession(sessionId(), deviceType()).catch(() => undefined);

    if (typeof PerformanceObserver === "undefined") return;

    const flush = (): void => {
      if (!isConsentGiven("analytics")) return;

      const navigation = performance.getEntriesByType("navigation")[0] as PerformanceNavigationTiming | undefined;
      if (navigation) report("TTFB", navigation.responseStart - navigation.requestStart);

      const paint = performance.getEntriesByName("first-contentful-paint")[0];
      if (paint) report("FCP", paint.startTime);
    };

    let lcp = 0;
    try {
      new PerformanceObserver((list) => {
        const entries = list.getEntries();
        const last = entries[entries.length - 1];
        if (last) lcp = last.startTime;
      }).observe({ type: "largest-contentful-paint", buffered: true });
    } catch {
      // przeglądarka nie wspiera LCP — pozostałe metryki nadal działają
    }

    let cls = 0;
    try {
      new PerformanceObserver((list) => {
        for (const entry of list.getEntries() as (PerformanceEntry & { value?: number; hadRecentInput?: boolean })[]) {
          if (!entry.hadRecentInput) cls += entry.value ?? 0;
        }
      }).observe({ type: "layout-shift", buffered: true });
    } catch {
      // brak layout-shift
    }

    let inp = 0;
    try {
      new PerformanceObserver((list) => {
        for (const entry of list.getEntries() as (PerformanceEntry & { duration?: number })[]) {
          const duration = entry.duration ?? 0;
          if (duration > inp) inp = duration;
        }
      }).observe({ type: "event", buffered: true, durationThreshold: 40 } as PerformanceObserverInit);
    } catch {
      // brak INP
    }

    const finish = (): void => {
      flush();
      report("CLS", cls);
      if (lcp > 0) report("LCP", lcp);
      if (inp > 0) report("INP", inp);
    };

    if (document.readyState === "complete") {
      finish();
      return;
    }
    window.addEventListener("load", finish, { once: true });
  });
}
