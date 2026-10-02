import { getPrisma } from "../db.mjs";
import { serializePost } from "../lib/serialize.mjs";

export async function handleListPosts(req, res) {
  const prisma = getPrisma();
  const category = req.query.category;
  const locality = req.query.locality;

  const where = {};

  if (locality) {
    where.localities = {
      some: { locality: { slug: String(locality) } },
    };
  } else if (category && category !== "all") {
    where.category = {
      OR: [{ id: category }, { slug: category }],
    };
  }

  const posts = await prisma.post.findMany({
    where,
    include: {
      category: true,
      localities: { include: { locality: true } },
      timeline: { orderBy: { sortOrder: "asc" } },
    },
    orderBy: { publishedAt: "desc" },
  });

  return res.json(posts.map(serializePost));
}

export async function handleGetPost(req, res) {
  const prisma = getPrisma();
  const post = await prisma.post.findUnique({
    where: { slug: req.params.slug },
    include: {
      category: true,
      localities: { include: { locality: true } },
      timeline: { orderBy: { sortOrder: "asc" } },
    },
  });

  if (!post) {
    return res.status(404).json({ error: "Artykuł nie znaleziony", code: "NOT_FOUND" });
  }

  await prisma.post.update({
    where: { id: post.id },
    data: { views: { increment: 1 } },
  });

  return res.json(serializePost({ ...post, views: post.views + 1 }));
}

export async function handleTrending(_req, res) {
  const prisma = getPrisma();
  const posts = await prisma.post.findMany({
    include: { category: true, timeline: true },
    orderBy: { views: "desc" },
    take: 5,
  });
  return res.json(posts.map(serializePost));
}

export async function handleSearch(req, res) {
  const q = String(req.query.q ?? "").trim().toLowerCase();
  if (!q) return res.json([]);

  const prisma = getPrisma();
  const posts = await prisma.post.findMany({
    include: { category: true, timeline: true },
    orderBy: { publishedAt: "desc" },
    take: 50,
  });

  const filtered = posts.filter(
    (p) =>
      p.title.toLowerCase().includes(q) ||
      p.summary.toLowerCase().includes(q) ||
      p.location.toLowerCase().includes(q)
  );

  return res.json(filtered.map(serializePost));
}
