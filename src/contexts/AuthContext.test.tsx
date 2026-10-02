import { describe, it, expect, beforeEach, vi } from "vitest";
import { renderHook, act, waitFor } from "@testing-library/react";
import { AuthProvider, useAuth } from "./AuthContext";
import { AUTH_STORAGE_KEYS } from "@/middleware/authRedirects";

const VALID_TOKEN = `lp_${"a".repeat(32)}`;

vi.mock("@/Api/service/auth.service", () => ({
  fetchCurrentUser: vi.fn().mockRejectedValue(new Error("offline")),
}));

function wrapper({ children }: { children: React.ReactNode }) {
  return <AuthProvider>{children}</AuthProvider>;
}

describe("AuthContext", () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it("startuje jako niezalogowany", async () => {
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.isLoading).toBe(false));
    expect(result.current.isAuthenticated).toBe(false);
    expect(result.current.user).toBeNull();
  });

  it("setSession zapisuje użytkownika i token", async () => {
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.isLoading).toBe(false));

    act(() => {
      result.current.setSession({
        token: VALID_TOKEN,
        user: {
          id: "1",
          email: "jan@test.pl",
          name: "Jan",
          role: "user",
        },
      });
    });

    expect(result.current.isAuthenticated).toBe(true);
    expect(result.current.user?.email).toBe("jan@test.pl");
    expect(localStorage.getItem(AUTH_STORAGE_KEYS.token)).toBe(VALID_TOKEN);
  });

  it("logout czyści sesję", async () => {
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.isLoading).toBe(false));

    act(() => {
      result.current.setSession({
        token: VALID_TOKEN,
        user: { id: "1", email: "a@b.c", role: "user" },
      });
    });

    act(() => result.current.logout());

    expect(result.current.isAuthenticated).toBe(false);
    expect(localStorage.getItem(AUTH_STORAGE_KEYS.token)).toBeNull();
  });

  it("getToken zwraca zapisany token", async () => {
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.isLoading).toBe(false));

    act(() => {
      result.current.setSession({
        token: VALID_TOKEN,
        user: { id: "1", email: "a@b.c", role: "user" },
      });
    });

    await expect(result.current.getToken()).resolves.toBe(VALID_TOKEN);
  });

  it("odrzuca nieprawidłowy token przy setSession", async () => {
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.isLoading).toBe(false));

    act(() => {
      result.current.setSession({
        token: "lp_mock_123",
        user: { id: "1", email: "a@b.c", role: "user" },
      });
    });

    expect(result.current.isAuthenticated).toBe(false);
  });
});
