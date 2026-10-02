import { randomUUID } from "node:crypto";
import { readFile, writeFile } from "node:fs/promises";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { scanPayload } from "../../scripts/security-patterns.mjs";

const __dirname = dirname(fileURLToPath(import.meta.url));
const EVENTS_FILE = join(__dirname, "..", "data", "security-events.json");

async function logSecurityEvent(event) {
  let events = [];
  try {
    const raw = await readFile(EVENTS_FILE, "utf8");
    events = JSON.parse(raw || "[]");
  } catch {
    events = [];
  }

  events.push({
    id: randomUUID(),
    ...event,
    createdAt: new Date().toISOString(),
    notifiedAt: null,
  });

  if (events.length > 500) events = events.slice(-500);
  await writeFile(EVENTS_FILE, JSON.stringify(events, null, 2), "utf8");
}

function hasScannableInput(req) {
  return (
    Object.keys(req.body ?? {}).length > 0 ||
    Object.keys(req.query ?? {}).length > 0 ||
    Object.keys(req.params ?? {}).length > 0
  );
}

/**
 * Globalny guard danych wejściowych. Skanuje body/query/params dla wszystkich metod,
 * dzięki czemu blokuje typowe SQL injection/XSS także w filtrach GET.
 */
export function securityMiddleware(req, res, next) {
  if (!hasScannableInput(req)) return next();

  const scanTarget = {
    body: req.body ?? {},
    query: req.query ?? {},
    params: req.params ?? {},
  };

  const result = scanPayload(scanTarget);

  if (result.blocked) {
    const event = {
      type: "INJECTION_BLOCKED",
      ip: req.ip ?? req.socket?.remoteAddress ?? "unknown",
      path: req.path,
      method: req.method,
      field: result.field ?? null,
      pattern: result.pattern ?? null,
      userAgent: req.get("user-agent") ?? null,
    };

    logSecurityEvent(event).catch((err) => {
      console.error("[security] Nie udało się zapisać zdarzenia:", err.message);
    });

    return res.status(400).json({
      error: "Nieprawidłowe dane wejściowe",
      code: "SECURITY_VIOLATION",
    });
  }

  next();
}
