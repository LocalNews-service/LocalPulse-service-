function compactRefs(refs = {}) {
  return Object.fromEntries(
    Object.entries(refs).filter(([, value]) => typeof value === "string" && value.length > 0)
  );
}

export function serializeNotification(notification) {
  return {
    id: notification.id,
    type: notification.type,
    title: notification.title,
    message: notification.message,
    link: notification.link,
    isRead: notification.isRead,
    readAt: notification.readAt?.toISOString?.() ?? null,
    createdAt: notification.createdAt.toISOString(),
    actor: notification.actor
      ? {
          id: notification.actor.id,
          name: notification.actor.name,
          role: notification.actor.role,
        }
      : null,
    refs: {
      submissionId: notification.submissionId,
      classifiedId: notification.classifiedId,
      businessListingId: notification.businessListingId,
      postId: notification.postId,
    },
  };
}

export async function createNotification(
  prisma,
  { userId, actorId, type = "SYSTEM", title, message, link, refs }
) {
  if (!userId) return null;

  return prisma.notification.create({
    data: {
      userId,
      actorId: actorId && actorId !== userId ? actorId : null,
      type,
      title,
      message,
      link,
      ...compactRefs(refs),
    },
  });
}

export async function notifyEditors(prisma, payload) {
  const editors = await prisma.user.findMany({
    where: { role: "EDITOR" },
    include: { settings: true },
  });

  const recipients = editors.filter(
    (editor) => editor.settings?.notifyOnSubmission !== false
  );

  if (recipients.length === 0) return 0;

  await prisma.notification.createMany({
    data: recipients.map((editor) => ({
      userId: editor.id,
      actorId: payload.actorId ?? null,
      type: payload.type ?? "SYSTEM",
      title: payload.title,
      message: payload.message,
      link: payload.link,
      ...compactRefs(payload.refs),
    })),
  });

  return recipients.length;
}

export async function recordModerationEvent(
  prisma,
  { entity, action, userId, editorId, note, refs }
) {
  return prisma.moderationEvent.create({
    data: {
      entity,
      action,
      userId: userId ?? null,
      editorId: editorId ?? null,
      note: note ?? null,
      ...compactRefs(refs),
    },
  });
}

export async function recordWorkflow(prisma, event, notifications = []) {
  const tasks = [];

  if (event) {
    tasks.push(recordModerationEvent(prisma, event));
  }

  for (const notification of notifications) {
    tasks.push(createNotification(prisma, notification));
  }

  return Promise.all(tasks);
}
