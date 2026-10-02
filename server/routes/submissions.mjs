import { z } from "zod";
import { getPrisma } from "../db.mjs";
import { serializeSubmission } from "../lib/serialize.mjs";
import { notifyEditors, recordModerationEvent } from "../lib/workflow.mjs";

const CreateSubmissionSchema = z.object({
  name: z.string().min(2),
  email: z.string().email(),
  phone: z.string().min(9),
  locationName: z.string().min(3),
  lat: z.coerce.number(),
  lng: z.coerce.number(),
  description: z.string().min(10),
  date: z.string().min(1),
  time: z.string().min(1),
  images: z.array(z.string()).optional(),
});

function parseOccurredAt(date, time) {
  const occurred = new Date(`${date}T${time}`);
  if (Number.isNaN(occurred.getTime())) {
    return new Date();
  }
  return occurred;
}

export async function handleCreateSubmission(req, res) {
  const parsed = CreateSubmissionSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({
      error: "Błąd walidacji zgłoszenia",
      code: "VALIDATION_ERROR",
      details: parsed.error.errors.map((e) => ({
        field: e.path.join("."),
        message: e.message,
      })),
    });
  }

  const data = parsed.data;
  const prisma = getPrisma();
  const userId = req.auth.userId;

  const submission = await prisma.submission.create({
    data: {
      userId,
      name: data.name,
      email: data.email,
      phone: data.phone,
      locationName: data.locationName,
      lat: data.lat,
      lng: data.lng,
      description: data.description,
      occurredAt: parseOccurredAt(data.date, data.time),
      images: {
        create: (data.images ?? []).slice(0, 5).map((url, index) => ({
          url,
          sortOrder: index,
        })),
      },
    },
    include: { images: true, post: true },
  });

  await Promise.all([
    recordModerationEvent(prisma, {
      entity: "SUBMISSION",
      action: "CREATED",
      userId,
      refs: { submissionId: submission.id },
      note: `Nowe zgłoszenie: ${submission.locationName}`,
    }),
    notifyEditors(prisma, {
      actorId: userId,
      type: "SUBMISSION_RECEIVED",
      title: "Nowe zgłoszenie od użytkownika",
      message: `${submission.name} zgłosił(a): ${submission.locationName}`,
      link: `/editor/submissions?status=PENDING`,
      refs: { submissionId: submission.id },
    }),
  ]);

  return res.status(201).json(serializeSubmission(submission));
}

export async function handleMySubmissions(req, res) {
  const prisma = getPrisma();
  const submissions = await prisma.submission.findMany({
    where: { userId: req.auth.userId },
    include: { images: true, post: true },
    orderBy: { createdAt: "desc" },
  });

  return res.json(submissions.map(serializeSubmission));
}

export async function handleGetSubmission(req, res) {
  const prisma = getPrisma();
  const submission = await prisma.submission.findUnique({
    where: { id: req.params.id },
    include: { images: true, post: true, user: true },
  });

  if (!submission) {
    return res.status(404).json({ error: "Zgłoszenie nie istnieje", code: "NOT_FOUND" });
  }

  const isOwner = submission.userId === req.auth.userId;
  const isEditor = req.auth.role === "EDITOR";
  if (!isOwner && !isEditor) {
    return res.status(403).json({ error: "Brak dostępu", code: "FORBIDDEN" });
  }

  return res.json({
    ...serializeSubmission(submission),
    user: {
      id: submission.user.id,
      name: submission.user.name,
      email: submission.user.email,
    },
  });
}
