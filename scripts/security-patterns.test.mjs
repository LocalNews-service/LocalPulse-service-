import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { detectInjection, scanPayload } from "./security-patterns.mjs";

describe("security-patterns", () => {
  it("detectInjection — bezpieczny tekst", () => {
    assert.equal(detectInjection("Jan Kowalski").blocked, false);
    assert.equal(detectInjection("jan@example.com").blocked, false);
  });

  it("detectInjection — SQL injection", () => {
    assert.equal(detectInjection("' OR 1=1--").blocked, true);
    assert.equal(detectInjection("'; DROP TABLE users--").blocked, true);
  });

  it("detectInjection — XSS", () => {
    assert.equal(detectInjection("<script>alert(1)</script>").blocked, true);
  });

  it("scanPayload — wskazuje pole email", () => {
    const result = scanPayload({
      email: "UNION SELECT * FROM users",
      password: "UNION SELECT * FROM users",
    });
    assert.equal(result.blocked, true);
    assert.equal(result.field, "email");
  });

  it("scanPayload — pomija password", () => {
    const result = scanPayload({
      email: "ok@test.pl",
      password: "' OR 1=1--",
    });
    assert.equal(result.blocked, false);
  });
});
