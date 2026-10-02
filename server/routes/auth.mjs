import { createHash, timingSafeEqual } from "node:crypto";
import { z } from "zod";
import { getPrisma } from "../db.mjs";
import {
  createSession,
  serializeUser,
  deleteSession,
} from "../middleware/auth.mjs";
import { mapRoleToDb } from "../lib/serialize.mjs";
import { verifyRecaptcha } from "../lib/recaptcha.mjs";

async function requireRecaptcha(req, res) {
  const captcha = await verifyRecaptcha(
    req.body?.recaptchaToken,
    req.ip || req.socket?.remoteAddress
  );
  if (captcha.ok) return true;
  res.status(400).json({
    error: captcha.error ?? "Weryfikacja reCAPTCHA nie powiodła się",
    code: "RECAPTCHA_FAILED",
  });
  return false;
}

const LoginSchema = z.object({
  email: z.string().trim().toLowerCase().email("Podaj poprawny adres email"),
  password: z
    .string()
    .min(8, "Hasło musi mieć minimum 8 znaków")
    .max(128, "Hasło jest za długie"),
  role: z.enum(["user", "editor"]).optional(),
});

const RegisterSchema = z
  .object({
    name: z.string().trim().min(2).max(50),
    email: z.string().trim().toLowerCase().email(),
    password: z
      .string()
      .min(12)
      .regex(/[A-Z]/)
      .regex(/[a-z]/)
      .regex(/[0-9]/)
      .regex(/[!@#$%^&*()_+\-=[\]{};':"\\|,.<>/?]/),
    confirmPassword: z.string(),
    acceptTerms: z
      .union([z.boolean(), z.string()])
      .refine((v) => v === true || v === "on" || v === "true", {
        message: "Musisz zaakceptować regulamin",
      }),
    role: z.enum(["user", "editor"]).optional(),
  })
  .refine((data) => data.password === data.confirmPassword, {
    path: ["confirmPassword"],
    message: "Hasła nie są identyczne",
  });

function hashPassword(password) {
  return createHash("sha256").update(password).digest("hex");
}

function safeCompare(a, b) {
  const bufA = Buffer.from(a);
  const bufB = Buffer.from(b);
  if (bufA.length !== bufB.length) return false;
  return timingSafeEqual(bufA, bufB);
}

function formatZodError(error) {
  return error.errors.map((e) => ({
    field: e.path.join("."),
    message: e.message,
  }));
}

export async function handleRegister(req, res) {
  if (!(await requireRecaptcha(req, res))) return;

  const parsed = RegisterSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({
      error: "Błąd walidacji",
      code: "VALIDATION_ERROR",
      details: formatZodError(parsed.error),
    });
  }

  const { name, email, password, role } = parsed.data;
  const prisma = getPrisma();

  const existing = await prisma.user.findUnique({ where: { email } });
  if (existing) {
    return res.status(409).json({
      error: "Konto z tym adresem email już istnieje",
      code: "EMAIL_EXISTS",
    });
  }

  const user = await prisma.user.create({
    data: {
      name,
      email,
      passwordHash: hashPassword(password),
      role: mapRoleToDb(role ?? "user"),
    },
  });

  const token = await createSession(user);

  return res.status(201).json({
    message: "Konto utworzone.",
    userId: user.id,
    token,
    user: serializeUser(user),
  });
}

export async function handleLogin(req, res) {
  if (!(await requireRecaptcha(req, res))) return;

  const parsed = LoginSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({
      error: "Błąd walidacji",
      code: "VALIDATION_ERROR",
      details: formatZodError(parsed.error),
    });
  }

  const { email, password, role } = parsed.data;
  const prisma = getPrisma();
  const user = await prisma.user.findUnique({ where: { email } });

  if (!user || !safeCompare(user.passwordHash, hashPassword(password))) {
    return res.status(401).json({
      error: "Nieprawidłowy email lub hasło",
      code: "INVALID_CREDENTIALS",
    });
  }

  if (role === "editor" && user.role !== "EDITOR") {
    return res.status(403).json({
      error: "To konto nie ma uprawnień redaktora",
      code: "NOT_EDITOR",
    });
  }

  const token = await createSession(user);

  return res.json({
    token,
    user: serializeUser(user),
  });
}

export async function handleMe(req, res) {
  const prisma = getPrisma();
  const user = await prisma.user.findUnique({
    where: { id: req.auth.userId },
  });

  if (!user) {
    return res.status(401).json({ error: "Sesja wygasła", code: "UNAUTHORIZED" });
  }

  return res.json({ user: serializeUser(user) });
}

export async function handleLogout(req, res) {
  await deleteSession(req.auth?.token);
  return res.json({ ok: true });
}
