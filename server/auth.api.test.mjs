import { describe, it, before, after, beforeEach } from "node:test";
import assert from "node:assert/strict";
import "dotenv/config";
import { getPrisma, disconnectPrisma } from "./db.mjs";

const registerPassword = "TestHaslo123!";
const validUser = {
  name: "Jan Testowy",
  email: `test-${Date.now()}@example.com`,
  password: registerPassword,
  confirmPassword: registerPassword,
  acceptTerms: true,
};

let server;
let baseUrl;
let createApp;

before(async () => {
  if (!process.env.DATABASE_URL) {
    console.warn("[auth.api.test] Pominięto — brak DATABASE_URL");
    return;
  }

  ({ createApp } = await import("./app.mjs"));
  const app = createApp();
  server = app.listen(0);
  await new Promise((resolve) => server.once("listening", resolve));
  const { port } = server.address();
  baseUrl = `http://127.0.0.1:${port}`;
});

after(async () => {
  if (server) {
    await new Promise((resolve) => server.close(resolve));
  }
  await disconnectPrisma();
});

beforeEach(async () => {
  if (!process.env.DATABASE_URL) return;
  const prisma = getPrisma();
  await prisma.session.deleteMany();
  await prisma.submissionImage.deleteMany();
  await prisma.submission.deleteMany();
  await prisma.classified.deleteMany();
  await prisma.businessListing.deleteMany();
  await prisma.sitePage.deleteMany();
  await prisma.postLocality.deleteMany();
  await prisma.postTimeline.deleteMany();
  await prisma.post.deleteMany();
  await prisma.locality.deleteMany();
  await prisma.editorSettings.deleteMany();
  await prisma.user.deleteMany();
});

async function post(path, body) {
  const res = await fetch(`${baseUrl}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  const data = await res.json().catch(() => ({}));
  return { res, data };
}

describe("Auth API", () => {
  it("GET /api/health zwraca ok", async (t) => {
    if (!process.env.DATABASE_URL) return t.skip();
    const res = await fetch(`${baseUrl}/api/health`);
    assert.equal(res.status, 200);
    const data = await res.json();
    assert.equal(data.ok, true);
  });

  it("rejestracja i logowanie działają", async (t) => {
    if (!process.env.DATABASE_URL) return t.skip();
    const email = `user-${Date.now()}@example.com`;
    const reg = await post("/api/auth/register", {
      ...validUser,
      email,
    });
    assert.equal(reg.res.status, 201);
    assert.ok(reg.data.token);
    assert.ok(reg.data.userId);
    assert.ok(reg.data.token);
    assert.equal(reg.data.user.email, email);

    const login = await post("/api/auth/login", {
      email,
      password: registerPassword,
    });
    assert.equal(login.res.status, 200);
    assert.ok(login.data.token);
  });
});
