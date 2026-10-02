import { z } from "zod";
import { getPrisma } from "../db.mjs";
import { serializeNotification } from "../lib/workflow.mjs";

const ListQuerySchema = z.object({
  unreadOnly: z
    .enum(["1", "true", "0", "false"])
    .optional()
    .transform((value) => value === "1" || value === "true"),
  limit: z.coerce.number().int().min(1).max(50).optional().default(20),
});

export async function handleListNotifications(req, res) {
  const parsed = ListQuerySchema.safeParse(req.query);
  if (!parsed.success) {
    return res.status(400).json({ error: "Nieprawidłowe parametry", code: "VALIDATION_ERROR" });
  }

  const prisma = getPrisma();
  const { unreadOnly, limit } = parsed.data;

  const [items, unreadCount] = await Promise.all([
    prisma.notification.findMany({
      where: {
        userId: req.auth.userId,
        ...(unreadOnly ? { isRead: false } : {}),
      },
      include: {
        actor: { select: { id: true, name: true, role: true } },
      },
      orderBy: { createdAt: "desc" },
      take: limit,
    }),
    prisma.notification.count({
      where: { userId: req.auth.userId, isRead: false },
    }),
  ]);

  return res.json({
    unreadCount,
    items: items.map(serializeNotification),
  });
}

export async function handleMarkNotificationRead(req, res) {
  const prisma = getPrisma();
  const notification = await prisma.notification.findUnique({
    where: { id: req.params.id },
  });

  if (!notification || notification.userId !== req.auth.userId) {
    return res.status(404).json({ error: "Powiadomienie nie istnieje", code: "NOT_FOUND" });
  }

  const updated = await prisma.notification.update({
    where: { id: notification.id },
    data: { isRead: true, readAt: new Date() },
    include: { actor: { select: { id: true, name: true, role: true } } },
  });

  return res.json(serializeNotification(updated));
}

export async function handleMarkAllNotificationsRead(req, res) {
  const prisma = getPrisma();
  await prisma.notification.updateMany({
    where: { userId: req.auth.userId, isRead: false },
    data: { isRead: true, readAt: new Date() },
  });

  return res.json({ ok: true });
}
