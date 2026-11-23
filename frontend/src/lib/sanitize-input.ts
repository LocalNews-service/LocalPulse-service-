const SKIP_SCAN_FIELDS = new Set(["password", "confirmPassword", "currentPassword", "newPassword"]);

const INJECTION_PATTERNS: RegExp[] = [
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
  return INJECTION_PATTERNS.some((pattern) => pattern.test(text));
}

export function validatePayload(data: Record<string, unknown>): { valid: boolean; field?: string } {
  for (const [key, value] of Object.entries(data)) {
    if (SKIP_SCAN_FIELDS.has(key)) {
      continue;
    }

    if (Array.isArray(value)) {
      for (const item of value) {
        const nested = validatePayload(
          typeof item === "object" && item !== null
            ? (item as Record<string, unknown>)
            : { [key]: item },
        );
        if (!nested.valid) return { ...nested, field: key };
      }
      continue;
    }

    if (typeof value === "object" && value !== null) {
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
