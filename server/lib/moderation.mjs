const STATUS_LABELS = {
  PENDING: "czeka na realizację",
  APPROVED: "zatwierdzone",
  REJECTED: "odrzucone",
  PUBLISHED: "opublikowane",
};

export function serializeModerationItem(item) {
  return {
    id: item.id,
    status: STATUS_LABELS[item.status] ?? item.status,
    statusCode: item.status,
    rejectionNote: item.rejectionNote ?? undefined,
    createdAt: item.createdAt.toISOString(),
    publishedAt: item.publishedAt?.toISOString() ?? undefined,
  };
}

export async function reviewContent(prisma, model, id, { action, rejectionNote, reviewerId }) {
  const existing = await prisma[model].findUnique({ where: { id } });
  if (!existing) return { error: "NOT_FOUND" };

  const now = new Date();
  const data =
    action === "approve"
      ? {
          status: "PUBLISHED",
          rejectionNote: null,
          reviewedById: reviewerId,
          reviewedAt: now,
          publishedAt: now,
        }
      : {
          status: "REJECTED",
          rejectionNote: rejectionNote ?? "Odrzucone przez redakcję",
          reviewedById: reviewerId,
          reviewedAt: now,
        };

  return prisma[model].update({
    where: { id },
    data,
    include: { user: { select: { id: true, name: true, email: true } } },
  });
}
