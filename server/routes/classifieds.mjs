import { z } from "zod";
import { getPrisma } from "../db.mjs";
import { serializeModerationItem, reviewContent } from "../lib/moderation.mjs";
import { createNotification, notifyEditors, recordModerationEvent } from "../lib/workflow.mjs";

function serializeClassified(c) {
  return {
    ...serializeModerationItem(c),
    title: c.title,
    description: c.description,
    category: c.category,
    price: c.price,
    location: c.location,
    contactPhone: c.contactPhone,
    contactEmail: c.contactEmail,
    isFeatured: c.isFeatured,
    user: c.user,
  };
}

const CreateSchema = z.object({
  title: z.string().min(5).max(120),
  description: z.string().min(20).max(5000),
  category: z.string().min(2).max(60),
  price: z.string().max(40).optional(),
  location: z.string().min(2).max(120),
  contactPhone: z.string().max(20).optional(),
  contactEmail: z.string().email().optional(),
});

const ReviewSchema = z.object({
  action: z.enum(["approve", "reject"]),
  rejectionNote: z.string().optional(),
});

export async function handleCreateClassified(req, res) {
  const parsed = CreateSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({ error: "Błąd walidacji", code: "VALIDATION_ERROR" });
  }

  const prisma = getPrisma();
  const item = await prisma.classified.create({
    data: { userId: req.auth.userId, ...parsed.data },
  });

  await Promise.all([
    recordModerationEvent(prisma, {
      entity: "CLASSIFIED",
      action: "CREATED",
      userId: req.auth.userId,
      refs: { classifiedId: item.id },
      note: `Nowe ogłoszenie: ${item.title}`,
    }),
    notifyEditors(prisma, {
      actorId: req.auth.userId,
      type: "CLASSIFIED_RECEIVED",
      title: "Nowe ogłoszenie do moderacji",
      message: item.title,
      link: "/editor/classifieds?status=PENDING",
      refs: { classifiedId: item.id },
    }),
  ]);

  return res.status(201).json(serializeClassified(item));
}

export async function handleMyClassifieds(req, res) {
  const prisma = getPrisma();
  const items = await prisma.classified.findMany({
    where: { userId: req.auth.userId },
    orderBy: { createdAt: "desc" },
  });
  return res.json(items.map(serializeClassified));
}

export async function handleListPublicClassifieds(req, res) {
  const prisma = getPrisma();
  const featured = req.query.featured === "1";
  const items = await prisma.classified.findMany({
    where: {
      status: "PUBLISHED",
      ...(featured ? { isFeatured: true } : {}),
    },
    orderBy: { publishedAt: "desc" },
    take: featured ? 10 : 50,
  });
  return res.json(items.map(serializeClassified));
}

export async function handleEditorListClassifieds(req, res) {
  const prisma = getPrisma();
  const status = req.query.status;
  const items = await prisma.classified.findMany({
    where: status ? { status } : undefined,
    include: { user: { select: { id: true, name: true, email: true } } },
    orderBy: { createdAt: "desc" },
  });
  return res.json(items.map(serializeClassified));
}

export async function handleReviewClassified(req, res) {
  const parsed = ReviewSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({ error: "Nieprawidłowe dane", code: "VALIDATION_ERROR" });
  }

  const prisma = getPrisma();
  const updated = await reviewContent(prisma, "classified", req.params.id, {
    ...parsed.data,
    reviewerId: req.auth.userId,
  });

  if (updated?.error) {
    return res.status(404).json({ error: "Nie znaleziono", code: "NOT_FOUND" });
  }

  await Promise.all([
    recordModerationEvent(prisma, {
      entity: "CLASSIFIED",
      action: parsed.data.action === "approve" ? "APPROVED" : "REJECTED",
      userId: updated.userId,
      editorId: req.auth.userId,
      refs: { classifiedId: updated.id },
      note: parsed.data.action === "reject" ? updated.rejectionNote : "Ogłoszenie zatwierdzone",
    }),
    createNotification(prisma, {
      userId: updated.userId,
      actorId: req.auth.userId,
      type: parsed.data.action === "approve" ? "CLASSIFIED_APPROVED" : "CLASSIFIED_REJECTED",
      title: parsed.data.action === "approve" ? "Ogłoszenie opublikowane" : "Ogłoszenie odrzucone",
      message:
        parsed.data.action === "approve"
          ? `Twoje ogłoszenie „${updated.title}” jest widoczne w serwisie.`
          : updated.rejectionNote ?? "Redakcja odrzuciła ogłoszenie.",
      link: parsed.data.action === "approve" ? "/ogloszenia/przegladaj" : "/user/classifieds",
      refs: { classifiedId: updated.id },
    }),
  ]);

  return res.json(serializeClassified(updated));
}

export async function handleEditorPatchClassified(req, res) {
  const prisma = getPrisma();
  const data = {};
  if (typeof req.body.isFeatured === "boolean") data.isFeatured = req.body.isFeatured;

  const item = await prisma.classified.update({
    where: { id: req.params.id },
    data,
    include: { user: { select: { id: true, name: true, email: true } } },
  });

  return res.json(serializeClassified(item));
}
