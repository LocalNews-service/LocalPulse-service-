import { z } from "zod";
import { getPrisma } from "../db.mjs";
import { serializeModerationItem, reviewContent } from "../lib/moderation.mjs";
import { createNotification, notifyEditors, recordModerationEvent } from "../lib/workflow.mjs";

function serializeBusiness(b) {
  return {
    ...serializeModerationItem(b),
    name: b.name,
    description: b.description,
    category: b.category,
    address: b.address,
    phone: b.phone,
    email: b.email,
    website: b.website,
    isPromoted: b.isPromoted,
    user: b.user,
  };
}

const CreateSchema = z.object({
  name: z.string().min(2).max(120),
  description: z.string().min(20).max(5000),
  category: z.string().min(2).max(60),
  address: z.string().min(5).max(200),
  phone: z.string().max(20).optional(),
  email: z.string().email().optional(),
  website: z.string().url().optional().or(z.literal("")),
});

const ReviewSchema = z.object({
  action: z.enum(["approve", "reject"]),
  rejectionNote: z.string().optional(),
});

export async function handleCreateBusiness(req, res) {
  const parsed = CreateSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({ error: "Błąd walidacji", code: "VALIDATION_ERROR" });
  }

  const prisma = getPrisma();
  const data = { ...parsed.data, website: parsed.data.website || null };
  const item = await prisma.businessListing.create({
    data: { userId: req.auth.userId, ...data },
  });

  await Promise.all([
    recordModerationEvent(prisma, {
      entity: "BUSINESS",
      action: "CREATED",
      userId: req.auth.userId,
      refs: { businessListingId: item.id },
      note: `Nowa firma: ${item.name}`,
    }),
    notifyEditors(prisma, {
      actorId: req.auth.userId,
      type: "BUSINESS_RECEIVED",
      title: "Nowa firma do moderacji",
      message: item.name,
      link: "/editor/business?status=PENDING",
      refs: { businessListingId: item.id },
    }),
  ]);

  return res.status(201).json(serializeBusiness(item));
}

export async function handleMyBusinesses(req, res) {
  const prisma = getPrisma();
  const items = await prisma.businessListing.findMany({
    where: { userId: req.auth.userId },
    orderBy: { createdAt: "desc" },
  });
  return res.json(items.map(serializeBusiness));
}

export async function handleListPublicBusinesses(req, res) {
  const prisma = getPrisma();
  const promoted = req.query.promoted === "1";
  const items = await prisma.businessListing.findMany({
    where: {
      status: "PUBLISHED",
      ...(promoted ? { isPromoted: true } : {}),
    },
    orderBy: { publishedAt: "desc" },
    take: promoted ? 10 : 50,
  });
  return res.json(items.map(serializeBusiness));
}

export async function handleEditorListBusinesses(req, res) {
  const prisma = getPrisma();
  const status = req.query.status;
  const items = await prisma.businessListing.findMany({
    where: status ? { status } : undefined,
    include: { user: { select: { id: true, name: true, email: true } } },
    orderBy: { createdAt: "desc" },
  });
  return res.json(items.map(serializeBusiness));
}

export async function handleReviewBusiness(req, res) {
  const parsed = ReviewSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({ error: "Nieprawidłowe dane", code: "VALIDATION_ERROR" });
  }

  const prisma = getPrisma();
  const updated = await reviewContent(prisma, "businessListing", req.params.id, {
    ...parsed.data,
    reviewerId: req.auth.userId,
  });

  if (updated?.error) {
    return res.status(404).json({ error: "Nie znaleziono", code: "NOT_FOUND" });
  }

  await Promise.all([
    recordModerationEvent(prisma, {
      entity: "BUSINESS",
      action: parsed.data.action === "approve" ? "APPROVED" : "REJECTED",
      userId: updated.userId,
      editorId: req.auth.userId,
      refs: { businessListingId: updated.id },
      note: parsed.data.action === "reject" ? updated.rejectionNote : "Firma zatwierdzona",
    }),
    createNotification(prisma, {
      userId: updated.userId,
      actorId: req.auth.userId,
      type: parsed.data.action === "approve" ? "BUSINESS_APPROVED" : "BUSINESS_REJECTED",
      title: parsed.data.action === "approve" ? "Firma opublikowana" : "Firma odrzucona",
      message:
        parsed.data.action === "approve"
          ? `Wizytówka „${updated.name}” jest widoczna w katalogu firm.`
          : updated.rejectionNote ?? "Redakcja odrzuciła wizytówkę firmy.",
      link: parsed.data.action === "approve" ? "/katalog-firm/przegladaj" : "/user/business",
      refs: { businessListingId: updated.id },
    }),
  ]);

  return res.json(serializeBusiness(updated));
}

export async function handleEditorPatchBusiness(req, res) {
  const prisma = getPrisma();
  const data = {};
  if (typeof req.body.isPromoted === "boolean") data.isPromoted = req.body.isPromoted;

  const item = await prisma.businessListing.update({
    where: { id: req.params.id },
    data,
    include: { user: { select: { id: true, name: true, email: true } } },
  });

  return res.json(serializeBusiness(item));
}
