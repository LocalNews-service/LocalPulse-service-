#!/usr/bin/env node
/**
 * Wysyła zaległe zdarzenia bezpieczeństwa do panelu redaktora (CMS).
 * Docelowo: POST na VITE_EDITOR_SECURITY_WEBHOOK lub wewnętrzne API.
 *
 * Uruchom: node scripts/notify-editor-security.mjs
 */

import { readFile, writeFile, access } from "node:fs/promises";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = join(fileURLToPath(import.meta.url), "..", "..");
const EVENTS_FILE = join(ROOT, "server", "data", "security-events.json");
const WEBHOOK = process.env.EDITOR_SECURITY_WEBHOOK ?? "";

async function fileExists(path) {
  try {
    await access(path);
    return true;
  } catch {
    return false;
  }
}

async function loadEvents() {
  if (!(await fileExists(EVENTS_FILE))) {
    return [];
  }
  const raw = await readFile(EVENTS_FILE, "utf8");
  return JSON.parse(raw || "[]");
}

async function saveEvents(events) {
  await writeFile(EVENTS_FILE, JSON.stringify(events, null, 2), "utf8");
}

async function notifyEditor(event) {
  if (!WEBHOOK) {
    console.log(
      `[PENDING] ${event.type} — ustaw EDITOR_SECURITY_WEBHOOK aby wysłać monit do redaktora`
    );
    console.log(JSON.stringify(event, null, 2));
    return false;
  }

  const response = await fetch(WEBHOOK, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      source: "localpulse-security",
      ...event,
    }),
  });

  if (!response.ok) {
    throw new Error(`Webhook failed: ${response.status}`);
  }

  return true;
}

async function main() {
  const events = await loadEvents();
  const pending = events.filter((e) => !e.notifiedAt);

  if (pending.length === 0) {
    console.log("Brak zdarzeń do wysłania.");
    return;
  }

  let sent = 0;
  for (const event of pending) {
    try {
      const ok = await notifyEditor(event);
      if (ok) {
        event.notifiedAt = new Date().toISOString();
        sent++;
      }
    } catch (err) {
      console.error(`Błąd wysyłki zdarzenia ${event.id}:`, err.message);
    }
  }

  await saveEvents(events);
  console.log(`Wysłano monitów: ${sent}/${pending.length}`);
}

main().catch((err) => {
  console.error(err);
  process.exitCode = 1;
});
