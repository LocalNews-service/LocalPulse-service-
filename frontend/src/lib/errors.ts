import { sendJsError } from "@/api/errors.api";
import { isConsentGiven, sessionId } from "@/lib/visitor";

const seen = new Set<string>();
const MAX_PER_SESSION = 20;

function deviceType(): string {
  const width = window.innerWidth;
  if (width < 768) return "mobile";
  return width < 1200 ? "tablet" : "desktop";
}

function clip(value: string, max: number): string {
  return value.length > max ? `${value.slice(0, max)}…` : value;
}

function capture(message: string, source: string, stack: string): void {
  if (!isConsentGiven("analytics")) return;

  const key = `${message}|${source}`;
  if (seen.has(key) || seen.size >= MAX_PER_SESSION) return;
  seen.add(key);

  void sendJsError({
    message: clip(message, 300),
    source: clip(source, 200),
    stack: clip(stack, 2000),
    path: window.location.pathname,
    deviceType: deviceType(),
    sessionId: sessionId(),
  }).catch(() => undefined);
}

export { capture as reportJsError };

// watchJsErrors reports uncaught errors so the share of broken sessions stays
// under half a percent; the same error is sent once per session.
export function watchJsErrors(): void {
  window.addEventListener("error", (event) => {
    const target = event.target as HTMLElement | null;
    if (target && target !== (window as unknown as HTMLElement) && "tagName" in target) {
      capture("Zasób nie wczytał się", `${target.tagName.toLowerCase()} ${(target as HTMLImageElement).src ?? ""}`, "");
      return;
    }

    const error = event.error instanceof Error ? event.error : null;
    capture(event.message || "Nieznany błąd", event.filename ?? "", error?.stack ?? "");
  });

  window.addEventListener("unhandledrejection", (event) => {
    const reason = event.reason;
    if (reason instanceof Error) {
      capture(reason.message, "promise", reason.stack ?? "");
      return;
    }
    capture(String(reason ?? "Odrzucona obietnica"), "promise", "");
  });
}
