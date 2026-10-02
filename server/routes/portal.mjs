import { z } from "zod";
import { getPrisma } from "../db.mjs";

function serializeBlock(block) {
  return {
    id: block.id,
    position: block.position.toLowerCase(),
    type: block.type.toLowerCase(),
    title: block.title,
    label: block.label,
    href: block.href,
    iconKey: block.iconKey,
    payload: block.payload,
    sortOrder: block.sortOrder,
    isActive: block.isActive,
  };
}

export async function handleListPortalBlocks(_req, res) {
  const prisma = getPrisma();
  const blocks = await prisma.portalBlock.findMany({
    where: { isActive: true },
    orderBy: [{ position: "asc" }, { sortOrder: "asc" }],
  });
  return res.json(blocks.map(serializeBlock));
}

export async function handleGetNotificationConfig(_req, res) {
  const prisma = getPrisma();
  let config = await prisma.notificationPromptConfig.findUnique({
    where: { id: "default" },
  });

  if (!config) {
    config = await prisma.notificationPromptConfig.create({
      data: { id: "default" },
    });
  }

  return res.json({
    title: config.title,
    subtitle: config.subtitle,
    instructionImageUrl: config.instructionImageUrl,
    fabEnabled: config.fabEnabled,
  });
}

const BlockSchema = z.object({
  position: z.enum(["left", "right"]),
  type: z.enum([
    "nav_link",
    "widget_weather",
    "widget_most_read",
    "widget_events",
    "widget_poll",
    "ad_banner",
    "magazine_cover",
  ]),
  title: z.string().max(120).optional().nullable(),
  label: z.string().min(1).max(200),
  href: z.string().max(500).optional().nullable(),
  iconKey: z.string().max(80).optional().nullable(),
  payload: z.record(z.unknown()).optional().nullable(),
  sortOrder: z.coerce.number().int().min(0).optional(),
  isActive: z.boolean().optional(),
});

const BlockUpdateSchema = BlockSchema.partial().extend({
  label: z.string().min(1).max(200).optional(),
});

function mapPosition(p) {
  return p === "right" ? "RIGHT" : "LEFT";
}

function mapType(t) {
  const map = {
    nav_link: "NAV_LINK",
    widget_weather: "WIDGET_WEATHER",
    widget_most_read: "WIDGET_MOST_READ",
    widget_events: "WIDGET_EVENTS",
    widget_poll: "WIDGET_POLL",
    ad_banner: "AD_BANNER",
    magazine_cover: "MAGAZINE_COVER",
  };
  return map[t] ?? "NAV_LINK";
}

export async function handleEditorListPortalBlocks(_req, res) {
  const prisma = getPrisma();
  const blocks = await prisma.portalBlock.findMany({
    orderBy: [{ position: "asc" }, { sortOrder: "asc" }],
  });
  return res.json(blocks.map(serializeBlock));
}

export async function handleCreatePortalBlock(req, res) {
  const parsed = BlockSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({ error: "Nieprawidłowe dane", code: "VALIDATION_ERROR" });
  }

  const data = parsed.data;
  const prisma = getPrisma();
  const block = await prisma.portalBlock.create({
    data: {
      position: mapPosition(data.position),
      type: mapType(data.type),
      title: data.title ?? null,
      label: data.label,
      href: data.href ?? null,
      iconKey: data.iconKey ?? null,
      payload: data.payload ?? undefined,
      sortOrder: data.sortOrder ?? 0,
      isActive: data.isActive ?? true,
    },
  });

  return res.status(201).json(serializeBlock(block));
}

export async function handleUpdatePortalBlock(req, res) {
  const parsed = BlockUpdateSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({ error: "Nieprawidłowe dane", code: "VALIDATION_ERROR" });
  }

  const prisma = getPrisma();
  const existing = await prisma.portalBlock.findUnique({ where: { id: req.params.id } });
  if (!existing) {
    return res.status(404).json({ error: "Nie znaleziono", code: "NOT_FOUND" });
  }

  const data = parsed.data;
  const block = await prisma.portalBlock.update({
    where: { id: req.params.id },
    data: {
      ...(data.position !== undefined && { position: mapPosition(data.position) }),
      ...(data.type !== undefined && { type: mapType(data.type) }),
      ...(data.title !== undefined && { title: data.title }),
      ...(data.label !== undefined && { label: data.label }),
      ...(data.href !== undefined && { href: data.href }),
      ...(data.iconKey !== undefined && { iconKey: data.iconKey }),
      ...(data.payload !== undefined && { payload: data.payload ?? undefined }),
      ...(data.sortOrder !== undefined && { sortOrder: data.sortOrder }),
      ...(data.isActive !== undefined && { isActive: data.isActive }),
    },
  });

  return res.json(serializeBlock(block));
}

export async function handleDeletePortalBlock(req, res) {
  const prisma = getPrisma();
  const existing = await prisma.portalBlock.findUnique({ where: { id: req.params.id } });
  if (!existing) {
    return res.status(404).json({ error: "Nie znaleziono", code: "NOT_FOUND" });
  }
  await prisma.portalBlock.delete({ where: { id: req.params.id } });
  return res.json({ ok: true });
}

const NotificationConfigSchema = z.object({
  title: z.string().min(1).max(120).optional(),
  subtitle: z.string().min(1).max(300).optional(),
  instructionImageUrl: z.string().max(500).optional().nullable(),
  fabEnabled: z.boolean().optional(),
});

export async function handleEditorGetNotificationConfig(_req, res) {
  const prisma = getPrisma();
  let config = await prisma.notificationPromptConfig.findUnique({
    where: { id: "default" },
  });
  if (!config) {
    config = await prisma.notificationPromptConfig.create({ data: { id: "default" } });
  }
  return res.json({
    title: config.title,
    subtitle: config.subtitle,
    instructionImageUrl: config.instructionImageUrl,
    fabEnabled: config.fabEnabled,
  });
}

export async function handleEditorUpdateNotificationConfig(req, res) {
  const parsed = NotificationConfigSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({ error: "Nieprawidłowe dane", code: "VALIDATION_ERROR" });
  }

  const prisma = getPrisma();
  const config = await prisma.notificationPromptConfig.upsert({
    where: { id: "default" },
    create: { id: "default", ...parsed.data },
    update: parsed.data,
  });

  return res.json({
    title: config.title,
    subtitle: config.subtitle,
    instructionImageUrl: config.instructionImageUrl,
    fabEnabled: config.fabEnabled,
  });
}
