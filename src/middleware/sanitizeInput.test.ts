import { describe, it, expect } from "vitest";
import { containsInjection, validatePayload } from "./sanitizeInput";

describe("sanitizeInput", () => {
  it("przepuszcza poprawne dane", () => {
    expect(containsInjection("Jan Kowalski")).toBe(false);
    expect(
      validatePayload({
        email: "jan@test.pl",
        password: "TestHaslo123!",
      }).valid
    ).toBe(true);
  });

  it("wykrywa SQL injection w emailu", () => {
    expect(containsInjection("' OR 1=1--")).toBe(true);
    const result = validatePayload({
      email: "' OR 1=1--",
      password: "dowolne-haslo",
    });
    expect(result.valid).toBe(false);
    expect(result.field).toBe("email");
  });

  it("nie skanuje pola password", () => {
    const result = validatePayload({
      email: "jan@test.pl",
      password: "' OR 1=1--",
    });
    expect(result.valid).toBe(true);
  });

  it("wykrywa XSS", () => {
    expect(containsInjection("<script>alert(1)</script>")).toBe(true);
  });

  it("odrzuca zbyt długi input", () => {
    expect(containsInjection("a".repeat(10_001))).toBe(true);
  });
});
