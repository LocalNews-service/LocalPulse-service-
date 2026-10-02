import { getPrisma } from "../db.mjs";

export function serializeLocality(locality) {
  return {
    id: locality.id,
    slug: locality.slug,
    label: locality.label,
    aliases: locality.aliases ?? [],
  };
}

export async function handleListLocalities(_req, res) {
  const prisma = getPrisma();
  const localities = await prisma.locality.findMany({
    orderBy: { sortOrder: "asc" },
  });
  return res.json(localities.map(serializeLocality));
}

export async function handleGetLocality(req, res) {
  const prisma = getPrisma();
  const locality = await prisma.locality.findUnique({
    where: { slug: req.params.slug },
  });

  if (!locality) {
    return res.status(404).json({ error: "Lokalizacja nie znaleziona", code: "NOT_FOUND" });
  }

  return res.json(serializeLocality(locality));
}
