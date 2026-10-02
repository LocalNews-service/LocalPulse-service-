import { createRequire } from "node:module";

const require = createRequire(import.meta.url);

/** @type {import('@prisma/client').PrismaClient | undefined} */
let prisma;
let PrismaClientCtor;

function loadPrismaClient() {
  if (PrismaClientCtor) return PrismaClientCtor;

  const prismaClientPackage = require("@prisma/client");
  PrismaClientCtor =
    prismaClientPackage.PrismaClient ?? prismaClientPackage.default?.PrismaClient;

  if (!PrismaClientCtor) {
    throw new Error(
      "Prisma Client nie jest wygenerowany. Uruchom `npm run db:generate` po instalacji zależności."
    );
  }

  return PrismaClientCtor;
}

export function getPrisma() {
  if (!process.env.DATABASE_URL) {
    throw new Error(
      "Brak DATABASE_URL. Ustaw connection string NeonDB w pliku .env"
    );
  }
  if (!prisma) {
    const PrismaClient = loadPrismaClient();
    prisma = new PrismaClient();
  }
  return prisma;
}

export async function disconnectPrisma() {
  if (prisma) {
    await prisma.$disconnect();
    prisma = undefined;
  }
}
