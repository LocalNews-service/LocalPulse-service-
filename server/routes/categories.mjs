import { getPrisma } from "../db.mjs";
import { serializeCategory } from "../lib/serialize.mjs";

export async function handleListCategories(_req, res) {
  const prisma = getPrisma();
  const categories = await prisma.category.findMany({
    orderBy: { sortOrder: "asc" },
  });

  return res.json([
    { id: "all", slug: "wszystkie", label: "Wszystkie" },
    ...categories.map(serializeCategory),
  ]);
}
