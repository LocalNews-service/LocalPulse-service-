import { z } from "zod";
import { getPrisma } from "../db.mjs";

function serializePage(page) {
  return {
    slug: page.slug,
    title: page.title,
    description: page.description,
    sections: page.sections,
    isPublished: page.isPublished,
    updatedAt: page.updatedAt.toISOString(),
  };
}

const PageSchema = z.object({
  title: z.string().min(1).max(120),
  description: z.string().min(1).max(500),
  sections: z.array(
    z.object({
      heading: z.string().max(120).optional(),
      paragraphs: z.array(z.string()),
      list: z.array(z.string()).optional(),
    })
  ),
  isPublished: z.boolean().optional(),
});

export async function handleGetPublicSitePage(req, res) {
  const prisma = getPrisma();
  const page = await prisma.sitePage.findFirst({
    where: { slug: req.params.slug, isPublished: true },
  });

  if (!page) {
    return res.status(404).json({ error: "Strona nie znaleziona", code: "NOT_FOUND" });
  }

  return res.json(serializePage(page));
}

export async function handleEditorListSitePages(_req, res) {
  const prisma = getPrisma();
  const pages = await prisma.sitePage.findMany({ orderBy: { slug: "asc" } });
  return res.json(pages.map(serializePage));
}

export async function handleEditorGetSitePage(req, res) {
  const prisma = getPrisma();
  const page = await prisma.sitePage.findUnique({ where: { slug: req.params.slug } });
  if (!page) {
    return res.status(404).json({ error: "Nie znaleziono", code: "NOT_FOUND" });
  }
  return res.json(serializePage(page));
}

export async function handleEditorUpsertSitePage(req, res) {
  const parsed = PageSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({ error: "Błąd walidacji", code: "VALIDATION_ERROR" });
  }

  const prisma = getPrisma();
  const page = await prisma.sitePage.upsert({
    where: { slug: req.params.slug },
    create: { slug: req.params.slug, ...parsed.data },
    update: parsed.data,
  });

  return res.json(serializePage(page));
}
