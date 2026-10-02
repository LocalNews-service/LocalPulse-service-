import { RegisterFormData } from "@/lib/validate/register.schema";
import { LoginFormData } from "@/lib/validate/auth.schema";
import { validatePayload } from "@/middleware/sanitizeInput";
import type { AuthSession } from "@/contexts/AuthContext";
import { apiFetch, parseJson, AuthApiError } from "./apiClient";

export { AuthApiError };

function guardClientPayload(data: Record<string, unknown>) {
  const check = validatePayload(data);
  if (!check.valid) {
    throw new AuthApiError(
      "Wykryto niedozwolone znaki w danych formularza",
      "SECURITY_VIOLATION"
    );
  }
}

export type RegisterResult = AuthSession | { message: string; userId: string };

export async function registerUser(
  data: RegisterFormData,
  options?: { role?: "user" | "editor"; recaptchaToken?: string }
): Promise<RegisterResult> {
  guardClientPayload(data as unknown as Record<string, unknown>);

  const response = await apiFetch("/api/auth/register", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      ...data,
      role: options?.role ?? "user",
      recaptchaToken: options?.recaptchaToken,
    }),
  });

  const result = await parseJson<{
    token?: string;
    user?: AuthSession["user"];
    message?: string;
    userId?: string;
  }>(response);

  if (result.token && result.user) {
    return { token: result.token, user: result.user };
  }

  return {
    message: result.message ?? "Konto utworzone.",
    userId: result.userId ?? "",
  };
}

export async function loginUser(
  data: LoginFormData & { role?: "user" | "editor"; recaptchaToken?: string }
): Promise<AuthSession> {
  guardClientPayload(data as unknown as Record<string, unknown>);

  const response = await apiFetch("/api/auth/login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });

  const result = await parseJson<AuthSession>(response);
  return { token: result.token, user: result.user };
}

export async function fetchCurrentUser(token: string) {
  const response = await apiFetch("/api/auth/me", {
    headers: { Authorization: `Bearer ${token}` },
  });

  const result = await parseJson<{ user: AuthSession["user"] }>(response);
  return result.user;
}
