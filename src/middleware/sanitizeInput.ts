/**
 * Klient — wstępna walidacja przed wysłaniem do API (spójna z server/scripts).
 */

const SKIP_SCAN_FIELDS = new Set([
  "password",
  "confirmPassword",
  "currentPassword",
  "newPassword",
]);

const INJECTION_PATTERNS = [
  /(\b(SELECT|INSERT|UPDATE|DELETE|DROP|UNION|ALTER|CREATE|TRUNCATE)\b)/i,
  /(\b(OR|AND)\b\s+['"]?\d+['"]?\s*=\s*['"]?\d+)/i,
  /(--|#|\/\*|\*\/)/,
  /(\bEXEC\b|\bEXECUTE\b|\bxp_)/i,
  /(<script[\s>]|javascript:|on\w+\s*=)/i,
  /(\.\.\/|\.\.\\)/,
];

export function containsInjection(value: unknown): boolean {
  if (value === null || value === undefined) return false;
  const text = String(value);
  if (text.length > 10_000) return true;
  return INJECTION_PATTERNS.some((p) => p.test(text));
}

export function validatePayload(
  data: Record<string, unknown>
): { valid: boolean; field?: string } {
  for (const [key, value] of Object.entries(data)) {
    if (SKIP_SCAN_FIELDS.has(key)) {
      continue;
    }

    if (typeof value === "object" && value !== null && !Array.isArray(value)) {
      const nested = validatePayload(value as Record<string, unknown>);
      if (!nested.valid) return nested;
      continue;
    }
    if (containsInjection(value)) {
      return { valid: false, field: key };
    }
  }
  return { valid: true };
}
