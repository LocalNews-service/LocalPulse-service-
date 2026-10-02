/**
 * Wzorce wykrywające próby SQL injection, XSS i podobne ataki.
 * Używane przez serwer API, middleware oraz skrypt skanujący.
 */

export const INJECTION_PATTERNS = [
  /(\b(SELECT|INSERT|UPDATE|DELETE|DROP|UNION|ALTER|CREATE|TRUNCATE)\b)/i,
  /(\b(OR|AND)\b\s+['"]?\d+['"]?\s*=\s*['"]?\d+)/i,
  /(--|#|\/\*|\*\/)/,
  /(\bEXEC\b|\bEXECUTE\b|\bxp_)/i,
  /(;[\s]*\b(DROP|DELETE|INSERT|UPDATE)\b)/i,
  /(\bUNION\b\s+\bALL\b\s+\bSELECT\b)/i,
  /('|")\s*;\s*(DROP|DELETE|INSERT|UPDATE)/i,
  /(\bSLEEP\s*\(|\bBENCHMARK\s*\()/i,
  /(<script[\s>]|javascript:|on\w+\s*=)/i,
  /(\.\.\/|\.\.\\)/,
];

/** Pola pomijane przy skanowaniu — hasła mogą zawierać znaki specjalne */
export const SKIP_SCAN_FIELDS = new Set([
  "password",
  "confirmPassword",
  "currentPassword",
  "newPassword",
]);

/**
 * @param {unknown} value
 * @returns {{ blocked: boolean; pattern?: string }}
 */
export function detectInjection(value) {
  if (value === null || value === undefined) {
    return { blocked: false };
  }

  const text = String(value);
  if (text.length > 10_000) {
    return { blocked: true, pattern: "INPUT_TOO_LONG" };
  }

  for (const pattern of INJECTION_PATTERNS) {
    if (pattern.test(text)) {
      return { blocked: true, pattern: pattern.source };
    }
  }

  return { blocked: false };
}

/**
 * @param {Record<string, unknown>} body
 * @returns {{ blocked: boolean; field?: string; pattern?: string }}
 */
export function scanPayload(body) {
  if (!body || typeof body !== "object") {
    return { blocked: false };
  }

  for (const [key, value] of Object.entries(body)) {
    if (SKIP_SCAN_FIELDS.has(key)) {
      continue;
    }

    if (Array.isArray(value)) {
      for (const item of value) {
        const nested = scanPayload(
          typeof item === "object" && item !== null ? item : { [key]: item }
        );
        if (nested.blocked) {
          return { ...nested, field: key };
        }
      }
      continue;
    }

    if (typeof value === "object" && value !== null) {
      const nested = scanPayload(value);
      if (nested.blocked) {
        return { ...nested, field: key };
      }
      continue;
    }

    const result = detectInjection(value);
    if (result.blocked) {
      return { blocked: true, field: key, pattern: result.pattern };
    }
  }

  return { blocked: false };
}
