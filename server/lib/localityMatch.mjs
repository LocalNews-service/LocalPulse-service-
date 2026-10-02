/**
 * Dopasowanie miejscowości w tekście posta (tytuł, lokalizacja, treść).
 */

export function slugify(text) {
  return String(text ?? "")
    .toLowerCase()
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/ł/g, "l")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
}

export function detectLocalityIds(text, localities) {
  let haystack = slugify(text);
  if (!haystack) return [];

  const matched = new Set();
  const sorted = [...localities].sort((a, b) => {
    const len = (loc) =>
      Math.max(loc.slug.length, slugify(loc.label).length, ...(loc.aliases ?? []).map((x) => slugify(x).length));
    return len(b) - len(a);
  });

  for (const loc of sorted) {
    const needles = [
      loc.slug,
      slugify(loc.label),
      ...(loc.aliases ?? []).map((a) => slugify(a)),
    ].filter((n) => n.length >= 3);

    for (const n of needles) {
      const idx = haystack.indexOf(n);
      if (idx === -1) continue;
      matched.add(loc.id);
      haystack =
        haystack.slice(0, idx) + "-".repeat(n.length) + haystack.slice(idx + n.length);
      break;
    }
  }

  return [...matched];
}

export async function syncPostLocalities(prisma, post) {
  const localities = await prisma.locality.findMany();
  const text = [post.title, post.summary, post.content, post.location].join(" ");
  const ids = detectLocalityIds(text, localities);

  await prisma.postLocality.deleteMany({ where: { postId: post.id } });

  if (ids.length > 0) {
    await prisma.postLocality.createMany({
      data: ids.map((localityId) => ({ postId: post.id, localityId })),
      skipDuplicates: true,
    });
  }

  return ids;
}

export async function retagAllPosts(prisma) {
  const posts = await prisma.post.findMany({
    select: {
      id: true,
      title: true,
      summary: true,
      content: true,
      location: true,
    },
  });

  for (const post of posts) {
    await syncPostLocalities(prisma, post);
  }

  return posts.length;
}
