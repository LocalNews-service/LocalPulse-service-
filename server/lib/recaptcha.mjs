/**
 * Weryfikacja Google reCAPTCHA v3 (serwer).
 * Ustaw RECAPTCHA_SECRET_KEY w .env.
 */
export async function verifyRecaptcha(token, remoteIp) {
  const secret = process.env.RECAPTCHA_SECRET_KEY?.trim();
  if (!secret) return { ok: true, skipped: true };

  if (!token || typeof token !== "string") {
    return { ok: false, error: "Brak tokenu reCAPTCHA" };
  }

  const params = new URLSearchParams({
    secret,
    response: token,
  });
  if (remoteIp) params.set("remoteip", remoteIp);

  const res = await fetch("https://www.google.com/recaptcha/api/siteverify", {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded" },
    body: params.toString(),
  });

  const data = await res.json().catch(() => ({}));
  const minScore = Number(process.env.RECAPTCHA_MIN_SCORE ?? 0.5);

  if (!data.success) {
    return { ok: false, error: "Weryfikacja reCAPTCHA nie powiodła się" };
  }

  if (typeof data.score === "number" && data.score < minScore) {
    return { ok: false, error: "Wynik reCAPTCHA zbyt niski" };
  }

  return { ok: true, score: data.score };
}
