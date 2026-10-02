import { describe, it, expect } from "vitest";
import { RegisterSchema } from "./register.schema";

const validPassword = "TestHaslo123!";

describe("RegisterSchema", () => {
  it("akceptuje poprawne dane", () => {
    const result = RegisterSchema.safeParse({
      name: "Jan Kowalski",
      email: "jan@test.pl",
      password: validPassword,
      confirmPassword: validPassword,
      acceptTerms: true,
    });
    expect(result.success).toBe(true);
  });

  it("odrzuca niezgodne hasła", () => {
    const result = RegisterSchema.safeParse({
      name: "Jan",
      email: "jan@test.pl",
      password: validPassword,
      confirmPassword: "InneHaslo123!",
      acceptTerms: true,
    });
    expect(result.success).toBe(false);
    if (!result.success) {
      const paths = result.error.issues.map((i) => i.path[0]);
      expect(paths).toContain("confirmPassword");
    }
  });

  it("wymaga akceptacji regulaminu", () => {
    const result = RegisterSchema.safeParse({
      name: "Jan",
      email: "jan@test.pl",
      password: validPassword,
      confirmPassword: validPassword,
      acceptTerms: false,
    });
    expect(result.success).toBe(false);
  });
});
