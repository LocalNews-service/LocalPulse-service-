import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, request } from "@/api/client";

function mockFetch(response: Partial<Response> & { json?: () => Promise<unknown> }) {
  const spy = vi.fn().mockResolvedValue({
    ok: true,
    status: 200,
    json: () => Promise.resolve({}),
    ...response,
  });
  vi.stubGlobal("fetch", spy);
  return spy;
}

describe("api client", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("sends the session token as a bearer header", async () => {
    const spy = mockFetch({});

    await request("/auth/session", { token: "lp_0123456789abcdef0123456789abcdef" });

    const [, init] = spy.mock.calls[0] as [string, RequestInit];
    expect((init.headers as Record<string, string>).Authorization).toBe(
      "Bearer lp_0123456789abcdef0123456789abcdef",
    );
  });

  it("builds the query string and drops empty values", async () => {
    const spy = mockFetch({});

    await request("/ads", { query: { page: 2, q: "", type: undefined, limit: 24 } });

    expect(spy.mock.calls[0][0]).toBe("/api/ads?page=2&limit=24");
  });

  it("prefers the server message and keeps field details", async () => {
    mockFetch({
      ok: false,
      status: 400,
      json: () =>
        Promise.resolve({
          error: "Błąd walidacji",
          code: "VALIDATION_ERROR",
          details: [{ field: "email", message: "Podaj poprawny adres email" }],
        }),
    });

    const error = await request("/auth/register", { method: "POST", body: {} }).catch((reason) => reason);

    expect(error).toBeInstanceOf(ApiError);
    expect((error as ApiError).message).toBe("Błąd walidacji");
    expect((error as ApiError).details?.[0].field).toBe("email");
  });

  it("falls back to the first field message", async () => {
    mockFetch({
      ok: false,
      status: 422,
      json: () => Promise.resolve({ details: [{ field: "name", message: "Imię jest za krótkie" }] }),
    });

    const error = await request("/auth/register", { method: "POST", body: {} }).catch((reason) => reason);

    expect((error as ApiError).message).toBe("Imię jest za krótkie");
  });
});
