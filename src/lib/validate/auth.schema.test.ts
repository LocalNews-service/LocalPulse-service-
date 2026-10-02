import { describe, it, expect } from "vitest";
import { LoginSchema } from "./auth.schema";

const validPassword = "haslo123";

describe("LoginSchema", () => {
  it("akceptuje poprawne dane", () => {
    const result = LoginSchema.safeParse({
      email: "  JAN@Test.PL  ",
      password: validPassword,
    });
    expect(result.success).toBe(true);
    if (result.success) {
      expect(result.data.email).toBe("jan@test.pl");
    }
  });

  it("odrzuca niepoprawny email", () => {
    const result = LoginSchema.safeParse({
      email: "not-an-email",
      password: validPassword,
    });
    expect(result.success).toBe(false);
  });

  it("odrzuca zbyt krótkie hasło", () => {
    const result = LoginSchema.safeParse({
      email: "jan@test.pl",
      password: "kr123",
    });
    expect(result.success).toBe(false);
  });

  it("akceptuje hasło ze znakiem # (nie skanowane jako injection)", () => {
    const result = LoginSchema.safeParse({
      email: "jan@test.pl",
      password: "haslo#123",
    });
    expect(result.success).toBe(true);
  });
});
