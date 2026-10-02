#!/usr/bin/env node
/**
 * Skanuje kod źródłowy pod kątem potencjalnych luk (raw SQL, niebezpieczne wzorce).
 * Uruchom: node scripts/scan-injection-risks.mjs
 */

import { readdir, readFile } from "node:fs/promises";
import { join, relative } from "node:path";
import { fileURLToPath } from "node:url";
const ROOT = join(fileURLToPath(import.meta.url), "..", "..");
const SCAN_DIRS = ["src", "server"];
const EXTENSIONS = new Set([".ts", ".tsx", ".js", ".jsx", ".mjs"]);

const SKIP_FILES = [
  "security-patterns.mjs",
  "sanitizeInput.ts",
  "security.mjs",
  "scan-injection-risks.mjs",
];

const RISKY_CODE_PATTERNS = [
  { id: "RAW_SQL_TEMPLATE", pattern: /`[^`]*\$\{[^}]+\}[^`]*(?:SELECT|INSERT|UPDATE|DELETE)/i },
  { id: "QUERY_CONCAT", pattern: /(?:query|sql)\s*=\s*[^;]*\+/i },
  { id: "EVAL_USAGE", pattern: /\beval\s*\(/ },
  { id: "DANGEROUS_INNER_HTML", pattern: /dangerouslySetInnerHTML/ },
  { id: "RAW_SQL_STRING", pattern: /['"`]\s*(SELECT|INSERT|UPDATE|DELETE)\s+/i },
];

let findings = 0;
let filesScanned = 0;

async function walk(dir) {
  let entries;
  try {
    entries = await readdir(dir, { withFileTypes: true });
  } catch {
    return;
  }

  for (const entry of entries) {
    const fullPath = join(dir, entry.name);
    if (entry.isDirectory()) {
      if (entry.name === "node_modules" || entry.name === "dist") continue;
      await walk(fullPath);
      continue;
    }

    const ext = entry.name.slice(entry.name.lastIndexOf("."));
    if (!EXTENSIONS.has(ext)) continue;

    filesScanned++;
    const content = await readFile(fullPath, "utf8");
    const rel = relative(ROOT, fullPath);
    if (SKIP_FILES.some((name) => rel.includes(name))) continue;

    const lines = content.split("\n");
    for (let i = 0; i < lines.length; i++) {
      const line = lines[i].trim();
      if (!line || line.startsWith("//") || line.startsWith("*")) continue;
      if (/^(import|export)\s/.test(line)) continue;

      for (const { id, pattern } of RISKY_CODE_PATTERNS) {
        if (pattern.test(lines[i])) {
          console.warn(`[WARN] ${rel}:${i + 1} — ${id}: ${line.slice(0, 100)}`);
          findings++;
          break;
        }
      }
    }
  }
}

console.log("Skanowanie luk bezpieczeństwa (LocalPulse)...\n");

for (const dir of SCAN_DIRS) {
  await walk(join(ROOT, dir));
}

console.log(`\nPrzeskanowano plików: ${filesScanned}`);
console.log(`Znaleziono ostrzeżeń: ${findings}`);

if (findings > 0) {
  process.exitCode = 1;
} else {
  console.log("Brak krytycznych ostrzeżeń.");
}
