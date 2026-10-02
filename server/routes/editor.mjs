import { z } from "zod";
import { getPrisma } from "../db.mjs";
import { serializePost, serializeSubmission, serializeUser } from "../lib/serialize.mjs";
import { uniquePostSlug } from "../lib/slug.mjs";
import { syncPostLocalities } from "../lib/localityMatch.mjs";
import { createNotification, recordModerationEvent } from "../lib/workflow.mjs";

const ReviewSchema = z.object({
  action: z.enum(["approve", "reject"]),
  rejectionNote: z.string().optional(),
});

const PostSchema = z.object({
  title: z.string().min(5),
  summary: z.string().min(10),
  content: z.string().min(20),
  categoryId: z.string().min(1),
  severity: z.enum(["low", "medium", "high", "critical"]),
  location: z.string().min(2),
  lat: z.coerce.number(),
  lng: z.coerce.number(),
  imageUrl: z.string().optional(),
  isBreaking: z.boolean().optional(),
  isLive: z.boolean().optional(),
  submissionId: z.string().optional(),
  localitySlugs: z.array(z.string()).optional(),
  timeline: z
    .array(
      z.object({
        time: z.string(),
        description: z.string(),
      })
    )
    .optional(),
});

const SettingsSchema = z.object({
  displayName: z.string().max(80).optional(),
  notifyOnSubmission: z.boolean().optional(),
  defaultCategoryId: z.string().optional().nullable(),
  emailSignature: z.string().max(2000).optional().nullable(),
});

export async function handleEditorOverview(_req, res) {
  const prisma = getPrisma();

  const [pending, approved, published, users, posts, classifiedsPending, businessPending] =
    await Promise.all([
      prisma.submission.count({ where: { status: "PENDING" } }),
      prisma.submission.count({ where: { status: "APPROVED" } }),
      prisma.submission.count({ where: { status: "PUBLISHED" } }),
      prisma.user.count({ where: { role: "USER" } }),
      prisma.post.count(),
      prisma.classified.count({ where: { status: "PENDING" } }),
      prisma.businessListing.count({ where: { status: "PENDING" } }),
    ]);

  return res.json({
    pending,
    approved,
    published,
    users,
    posts,
    classifiedsPending,
    businessPending,
  });
}

export async function handleListSubmissions(req, res) {
  const prisma = getPrisma();
  const status = req.query.status;

  const submissions = await prisma.submission.findMany({
    where: status ? { status } : undefined,
    include: {
      images: true,
      post: true,
      user: { select: { id: true, name: true, email: true } },
    },
    orderBy: { createdAt: "desc" },
  });

  return res.json(
    submissions.map((s) => ({
      ...serializeSubmission(s),
      user: s.user,
    }))
  );
}

export async function handleReviewSubmission(req, res) {
  const parsed = ReviewSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({ error: "Nieprawidłowe dane", code: "VALIDATION_ERROR" });
  }

  const prisma = getPrisma();
  const submission = await prisma.submission.findUnique({
    where: { id: req.params.id },
    include: { images: true, post: true },
  });

  if (!submission) {
    return res.status(404).json({ error: "Zgłoszenie nie istnieje", code: "NOT_FOUND" });
  }

  if (submission.status !== "PENDING") {
    return res.status(400).json({
      error: "To zgłoszenie zostało już rozpatrzone",
      code: "ALREADY_REVIEWED",
    });
  }

  const { action, rejectionNote } = parsed.data;

  const updated = await prisma.submission.update({
    where: { id: submission.id },
    data: {
      status: action === "approve" ? "APPROVED" : "REJECTED",
      rejectionNote: action === "reject" ? rejectionNote ?? "Odrzucone przez redakcję" : null,
      reviewedById: req.auth.userId,
      reviewedAt: new Date(),
    },
    include: { images: true, post: true },
  });

  await Promise.all([
    recordModerationEvent(prisma, {
      entity: "SUBMISSION",
      action: action === "approve" ? "APPROVED" : "REJECTED",
      userId: submission.userId,
      editorId: req.auth.userId,
      refs: { submissionId: submission.id },
      note: action === "reject" ? updated.rejectionNote : "Zgłoszenie zatwierdzone przez redakcję",
    }),
    createNotification(prisma, {
      userId: submission.userId,
      actorId: req.auth.userId,
      type: action === "approve" ? "SUBMISSION_APPROVED" : "SUBMISSION_REJECTED",
      title: action === "approve" ? "Zgłoszenie zatwierdzone" : "Zgłoszenie odrzucone",
      message:
        action === "approve"
          ? "Redakcja zatwierdziła Twoje zgłoszenie. Teraz może powstać z niego artykuł."
          : updated.rejectionNote ?? "Redakcja odrzuciła zgłoszenie.",
      link: `/user/history/${submission.id}`,
      refs: { submissionId: submission.id },
    }),
  ]);

  return res.json(serializeSubmission(updated));
}

export async function handleListUsers(_req, res) {
  const prisma = getPrisma();
  const users = await prisma.user.findMany({
    where: { role: "USER" },
    orderBy: { createdAt: "desc" },
    include: {
      _count: { select: { submissions: true } },
      submissions: {
        take: 3,
        orderBy: { createdAt: "desc" },
        include: { images: true, post: true },
      },
    },
  });

  return res.json(
    users.map((u) => ({
      ...serializeUser(u),
      submissionsCount: u._count.submissions,
      recentSubmissions: u.submissions.map(serializeSubmission),
    }))
  );
}

export async function handleListEditorPosts(req, res) {
  const prisma = getPrisma();
  const category = req.query.category;
  const where = {};
  if (category && category !== "all") {
    where.category = {
      OR: [{ id: category }, { slug: category }],
    };
  }

  const posts = await prisma.post.findMany({
    where,
    include: { category: true, timeline: { orderBy: { sortOrder: "asc" } } },
    orderBy: { publishedAt: "desc" },
  });
  return res.json(posts.map(serializePost));
}

export async function handleCreatePost(req, res) {
  const parsed = PostSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({
      error: "Błąd walidacji artykułu",
      code: "VALIDATION_ERROR",
      details: parsed.error.errors,
    });
  }

  const data = parsed.data;
  const prisma = getPrisma();

  let submission = null;
  if (data.submissionId) {
    submission = await prisma.submission.findUnique({
      where: { id: data.submissionId },
      include: { images: { orderBy: { sortOrder: "asc" } } },
    });
    if (!submission) {
      return res.status(404).json({ error: "Zgłoszenie nie istnieje", code: "NOT_FOUND" });
    }
    if (submission.status !== "APPROVED" && submission.status !== "PUBLISHED") {
      return res.status(400).json({
        error: "Zgłoszenie musi być zatwierdzone przed publikacją",
        code: "SUBMISSION_NOT_APPROVED",
      });
    }
  }

  const slug = await uniquePostSlug(prisma, data.title);

  const post = await prisma.post.create({
    data: {
      slug,
      title: data.title,
      summary: data.summary,
      content: data.content,
      categoryId: data.categoryId,
      severity: data.severity,
      location: data.location,
      lat: data.lat,
      lng: data.lng,
      imageUrl: data.imageUrl ?? submission?.images?.[0]?.url ?? null,
      isBreaking: data.isBreaking ?? false,
      isLive: data.isLive ?? false,
      authorId: req.auth.userId,
      submissionId: data.submissionId ?? null,
      timeline: {
        create: (data.timeline ?? []).map((entry, index) => ({
          time: entry.time,
          description: entry.description,
          sortOrder: index,
        })),
      },
    },
    include: {
      category: true,
      localities: { include: { locality: true } },
      timeline: { orderBy: { sortOrder: "asc" } },
    },
  });

  if (data.localitySlugs?.length) {
    const localities = await prisma.locality.findMany({
      where: { slug: { in: data.localitySlugs } },
    });
    await prisma.postLocality.deleteMany({ where: { postId: post.id } });
    await prisma.postLocality.createMany({
      data: localities.map((locality) => ({ postId: post.id, localityId: locality.id })),
      skipDuplicates: true,
    });
  } else {
    await syncPostLocalities(prisma, post);
  }

  const tagged = await prisma.post.findUnique({
    where: { id: post.id },
    include: {
      category: true,
      localities: { include: { locality: true } },
      timeline: { orderBy: { sortOrder: "asc" } },
    },
  });

  if (data.submissionId) {
    await prisma.submission.update({
      where: { id: data.submissionId },
      data: { status: "PUBLISHED" },
    });

    await Promise.all([
      recordModerationEvent(prisma, {
        entity: "POST",
        action: "PUBLISHED",
        userId: submission?.userId,
        editorId: req.auth.userId,
        refs: { submissionId: data.submissionId, postId: post.id },
        note: `Opublikowano artykuł: ${post.title}`,
      }),
      createNotification(prisma, {
        userId: submission?.userId,
        actorId: req.auth.userId,
        type: "POST_PUBLISHED",
        title: "Twoje zgłoszenie jest już artykułem",
        message: `Redakcja opublikowała artykuł: ${post.title}`,
        link: `/artykuly/${post.slug}`,
        refs: { submissionId: data.submissionId, postId: post.id },
      }),
    ]);
  }

  return res.status(201).json(serializePost(tagged));
}

export async function handleGetSettings(req, res) {
  const prisma = getPrisma();
  let settings = await prisma.editorSettings.findUnique({
    where: { userId: req.auth.userId },
  });

  if (!settings) {
    settings = await prisma.editorSettings.create({
      data: { userId: req.auth.userId },
    });
  }

  return res.json(settings);
}

export async function handleUpdateSettings(req, res) {
  const parsed = SettingsSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({ error: "Błąd walidacji", code: "VALIDATION_ERROR" });
  }

  const prisma = getPrisma();
  const settings = await prisma.editorSettings.upsert({
    where: { userId: req.auth.userId },
    create: { userId: req.auth.userId, ...parsed.data },
    update: parsed.data,
  });

  return res.json(settings);
}

export async function handleSubmissionForPost(req, res) {
  const prisma = getPrisma();
  const submission = await prisma.submission.findUnique({
    where: { id: req.params.id },
    include: { images: true, post: true },
  });

  if (!submission) {
    return res.status(404).json({ error: "Zgłoszenie nie istnieje", code: "NOT_FOUND" });
  }

  return res.json({
    submission: serializeSubmission(submission),
    suggestedPost: {
      title: submission.description.slice(0, 120),
      summary: submission.description.slice(0, 280),
      content: submission.description,
      categoryId: "accident",
      severity: "medium",
      location: submission.locationName,
      lat: submission.lat,
      lng: submission.lng,
      imageUrl: submission.images[0]?.url ?? "",
      submissionId: submission.id,
    },
  });
}
