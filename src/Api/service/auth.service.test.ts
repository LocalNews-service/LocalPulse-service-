import { describe, it, expect, vi, beforeEach } from "vitest";
import {
  AuthApiError,
  loginUser,
  registerUser,
} from "./auth.service";

const validLogin = {
  email: "jan@test.pl",
  password: "haslo123",
};

describe("auth.service", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it("loginUser zwraca sesję przy sukcesie", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({
          token: "lp_test_token",
          user: {
            id: "1",
            email: validLogin.email,
            name: "Jan",
            role: "user",
          },
        }),
      })
    );

    const session = await loginUser(validLogin);
    expect(session.token).toBe("lp_test_token");
    expect(session.user.email).toBe(validLogin.email);
  });

  it("rzuca AuthApiError przy błędzie API", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: false,
        json: async () => ({
          error: "Nieprawidłowy email lub hasło",
          code: "INVALID_CREDENTIALS",
        }),
      })
    );

    await expect(loginUser(validLogin)).rejects.toMatchObject({
      name: "AuthApiError",
      code: "INVALID_CREDENTIALS",
    });
  });

  it("nie blokuje hasła z wzorcem injection (pole password pomijane)", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        token: "lp_t",
        user: { id: "1", email: validLogin.email, role: "user" },
      }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await loginUser({ ...validLogin, password: "' OR 1=1--" });
    expect(fetchMock).toHaveBeenCalled();
  });

  it("registerUser wywołuje endpoint rejestracji", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ message: "OK", userId: "u1" }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await registerUser({
      name: "Jan",
      email: "jan@test.pl",
      password: "TestHaslo123!",
      confirmPassword: "TestHaslo123!",
      acceptTerms: true,
    });

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/auth/register",
      expect.objectContaining({ method: "POST" })
    );
  });
});
