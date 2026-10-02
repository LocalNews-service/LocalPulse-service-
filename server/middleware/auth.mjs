import { randomUUID } from "node:crypto";
import { getPrisma } from "../db.mjs";
import { serializeUser } from "../lib/serialize.mjs";

const SESSION_TTL_MS = 7 * 24 * 60 * 60 * 1000;

export function createToken() {
  return `lp_${randomUUID().replace(/-/g, "")}`;
}

export async function createSession(user) {
  const prisma = getPrisma();
  const token = createToken();
  const expiresAt = new Date(Date.now() + SESSION_TTL_MS);

  await prisma.session.create({
    data: {
      token,
      userId: user.id,
      role: user.role,
      expiresAt,
    },
  });

  return token;
}

export async function getSession(token) {
  if (!token || !token.startsWith("lp_")) return null;

  const prisma = getPrisma();
  const session = await prisma.session.findUnique({
    where: { token },
    include: { user: true },
  });

  if (!session) return null;
  if (session.expiresAt < new Date()) {
    await prisma.session.delete({ where: { token } }).catch(() => {});
    return null;
  }

  return {
    userId: session.userId,
    role: session.role,
    user: session.user,
  };
}

export async function deleteSession(token) {
  if (!token) return;
  const prisma = getPrisma();
  await prisma.session.delete({ where: { token } }).catch(() => {});
}

export function requireAuth(req, res, next) {
  const header = req.get("authorization") ?? "";
  const token = header.startsWith("Bearer ") ? header.slice(7) : null;

  getSession(token)
    .then((session) => {
      if (!session) {
        return res
          .status(401)
          .json({ error: "Wymagane logowanie", code: "UNAUTHORIZED" });
      }
      req.auth = {
        token,
        userId: session.userId,
        role: session.role,
        user: session.user,
      };
      next();
    })
    .catch(next);
}

export function requireEditor(req, res, next) {
  if (req.auth?.role !== "EDITOR") {
    return res.status(403).json({
      error: "Wymagane uprawnienia redaktora",
      code: "FORBIDDEN",
    });
  }
  next();
}

export async function attachUser(req, _res, next) {
  try {
    const header = req.get("authorization") ?? "";
    const token = header.startsWith("Bearer ") ? header.slice(7) : null;
    const session = await getSession(token);
    if (session) {
      req.auth = {
        token,
        userId: session.userId,
        role: session.role,
        user: session.user,
      };
    }
    next();
  } catch (err) {
    next(err);
  }
}

export { serializeUser };
