import "dotenv/config";
import { createHash } from "node:crypto";
import { getPrisma, disconnectPrisma } from "./db.mjs";
import { retagAllPosts } from "./lib/localityMatch.mjs";
import { SITE_PAGES_SEED } from "./content/sitePagesSeed.mjs";

const CATEGORIES = [
  { id: "accident", slug: "wypadki", label: "Wypadki", sortOrder: 1 },
  { id: "fire", slug: "pozary", label: "Pożary", sortOrder: 2 },
  { id: "police", slug: "policja", label: "Policja", sortOrder: 3 },
  { id: "emergency", slug: "ratunkowe", label: "Ratunkowe", sortOrder: 4 },
  { id: "weather", slug: "pogoda", label: "Pogoda", sortOrder: 5 },
  { id: "crime", slug: "przestepstwa", label: "Przestępstwa", sortOrder: 6 },
];

const LOCALITIES = [
  { slug: "bilgoraj", label: "Biłgoraj", aliases: ["Bilgoraj", "biłgoraj"], sortOrder: 1 },
  { slug: "tereszpol", label: "Tereszpol", aliases: ["tereszpol"], sortOrder: 2 },
  { slug: "jozefow", label: "Józefów", aliases: ["Jozefow", "józefów"], sortOrder: 3 },
  { slug: "tarnogrod", label: "Tarnogród", aliases: ["Tarnogrod"], sortOrder: 4 },
  { slug: "turobin", label: "Turobin", aliases: [], sortOrder: 5 },
  { slug: "aleksandrow", label: "Aleksandrów", aliases: ["Aleksandrow"], sortOrder: 6 },
  { slug: "biszcza", label: "Biszcza", aliases: [], sortOrder: 7 },
  { slug: "lukowa", label: "Łukowa", aliases: ["Lukowa"], sortOrder: 8 },
  { slug: "goraj", label: "Goraj", aliases: [], sortOrder: 9 },
  { slug: "ksiezpol", label: "Księżpol", aliases: ["Ksiezpol"], sortOrder: 10 },
  { slug: "obsza", label: "Obsza", aliases: [], sortOrder: 11 },
  { slug: "potok-gorny", label: "Potok Górny", aliases: ["Potok Gorny"], sortOrder: 12 },
  { slug: "frampol", label: "Frampol", aliases: [], sortOrder: 13 },
];

function hashPassword(password) {
  return createHash("sha256").update(password).digest("hex");
}

async function main() {
  const prisma = getPrisma();

  for (const cat of CATEGORIES) {
    await prisma.category.upsert({
      where: { id: cat.id },
      create: cat,
      update: { slug: cat.slug, label: cat.label, sortOrder: cat.sortOrder },
    });
  }

  const editorEmail = process.env.SEED_EDITOR_EMAIL?.trim().toLowerCase();
  const editorPassword = process.env.SEED_EDITOR_PASSWORD;

  if (editorEmail && editorPassword) {
    await prisma.user.upsert({
      where: { email: editorEmail },
      create: {
        email: editorEmail,
        name: process.env.SEED_EDITOR_NAME ?? "Redaktor",
        passwordHash: hashPassword(editorPassword),
        role: "EDITOR",
        emailVerified: true,
        settings: { create: {} },
      },
      update: {
        name: process.env.SEED_EDITOR_NAME ?? "Redaktor",
        passwordHash: hashPassword(editorPassword),
        role: "EDITOR",
      },
    });
    console.log(`[seed] Redaktor: ${editorEmail}`);
  } else {
    console.log(
      "[seed] Pominięto konto redaktora — ustaw SEED_EDITOR_EMAIL i SEED_EDITOR_PASSWORD w .env"
    );
  }

  const PORTAL_BLOCKS = [
    { position: "LEFT", type: "NAV_LINK", label: "Wiadomości", href: "/", iconKey: "newspaper", sortOrder: 1 },
    { position: "LEFT", type: "NAV_LINK", label: "Sport", href: "/kategoria/sport", iconKey: "trophy", sortOrder: 2 },
    { position: "LEFT", type: "NAV_LINK", label: "Kultura", href: "/kategoria/kultura", iconKey: "palette", sortOrder: 3 },
    { position: "LEFT", type: "NAV_LINK", label: "Ogłoszenia", href: "/sekcje", iconKey: "megaphone", sortOrder: 4 },
    { position: "LEFT", type: "NAV_LINK", label: "Katalog firm", href: "/sekcje", iconKey: "building", sortOrder: 5 },
    { position: "LEFT", type: "NAV_LINK", label: "Pogoda", href: "/sekcje", iconKey: "cloud", sortOrder: 6 },
    { position: "LEFT", type: "NAV_LINK", label: "Nekrologi", href: "/sekcje", iconKey: "flower", sortOrder: 7 },
    { position: "LEFT", type: "NAV_LINK", label: "Foto/Wideo", href: "/sekcje", iconKey: "camera", sortOrder: 8 },
    {
      position: "RIGHT",
      type: "WIDGET_WEATHER",
      title: "Pogoda",
      label: "Biłgoraj",
      payload: { temp: "12°C", condition: "Pochmurno" },
      sortOrder: 1,
    },
    {
      position: "RIGHT",
      type: "WIDGET_MOST_READ",
      title: "Najczęściej czytane",
      label: "Top artykuły",
      payload: { items: [] },
      sortOrder: 2,
    },
    {
      position: "RIGHT",
      type: "WIDGET_EVENTS",
      title: "Kalendarz imprez",
      label: "Nadchodzące wydarzenia",
      payload: { items: [] },
      sortOrder: 3,
    },
    {
      position: "RIGHT",
      type: "WIDGET_POLL",
      title: "Sonda",
      label: "Czy korzystasz z powiadomień?",
      payload: {
        question: "Czy korzystasz z powiadomień push?",
        options: ["Tak", "Nie", "Jeszcze nie"],
      },
      sortOrder: 4,
    },
    {
      position: "RIGHT",
      type: "MAGAZINE_COVER",
      title: "Tygodniki lokalne",
      label: "Tygodnik Siedlecki",
      href: "#",
      payload: { imageUrl: "/images/event1.jpg" },
      sortOrder: 5,
    },
  ];

  const blockCount = await prisma.portalBlock.count();
  if (blockCount === 0) {
    for (const block of PORTAL_BLOCKS) {
      await prisma.portalBlock.create({ data: block });
    }
    console.log("[seed] Sekcje portalu utworzone.");
  }

  await prisma.notificationPromptConfig.upsert({
    where: { id: "default" },
    create: { id: "default" },
    update: {},
  });

  for (const loc of LOCALITIES) {
    await prisma.locality.upsert({
      where: { slug: loc.slug },
      create: loc,
      update: { label: loc.label, aliases: loc.aliases, sortOrder: loc.sortOrder },
    });
  }
  console.log("[seed] Lokalizacje zsynchronizowane.");

  for (const page of SITE_PAGES_SEED) {
    await prisma.sitePage.upsert({
      where: { slug: page.slug },
      create: page,
      update: {
        title: page.title,
        description: page.description,
        sections: page.sections,
      },
    });
  }
  console.log("[seed] Strony informacyjne zsynchronizowane.");

  const tagged = await retagAllPosts(prisma);
  if (tagged > 0) {
    console.log(`[seed] Przetworzono tagi miejscowości dla ${tagged} postów.`);
  }

  console.log("[seed] Kategorie zsynchronizowane.");
}

main()
  .catch((err) => {
    console.error(err);
    process.exit(1);
  })
  .finally(() => disconnectPrisma());
