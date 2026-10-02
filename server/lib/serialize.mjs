const STATUS_LABELS = {
  PENDING: "czeka na realizację",
  APPROVED: "zatwierdzone",
  REJECTED: "odrzucone",
  PUBLISHED: "wrzucone na serwis",
};

export function mapRoleToClient(role) {
  return role === "EDITOR" ? "editor" : "user";
}

export function mapRoleToDb(role) {
  return role === "editor" ? "EDITOR" : "USER";
}

export function serializeUser(user) {
  return {
    id: user.id,
    email: user.email,
    name: user.name,
    role: mapRoleToClient(user.role),
  };
}

export function serializeSubmission(submission) {
  const date = submission.occurredAt ?? submission.createdAt;
  return {
    id: submission.id,
    status: STATUS_LABELS[submission.status] ?? submission.status,
    statusCode: submission.status,
    date: date.toISOString().slice(0, 10),
    time: date.toISOString().slice(11, 16),
    locationName: submission.locationName,
    description: submission.description,
    name: submission.name,
    email: submission.email,
    phone: submission.phone,
    lat: submission.lat,
    lng: submission.lng,
    images: (submission.images ?? []).map((img) => img.url),
    articleLink: submission.post?.slug
      ? `/artykuly/${submission.post.slug}`
      : undefined,
    rejectionNote: submission.rejectionNote ?? undefined,
    userId: submission.userId,
    createdAt: submission.createdAt.toISOString(),
  };
}

export function serializePost(post) {
  const localityTags = (post.localities ?? []).map((pl) => ({
    slug: pl.locality.slug,
    label: pl.locality.label,
  }));

  return {
    id: post.id,
    slug: post.slug,
    title: post.title,
    summary: post.summary,
    content: post.content,
    category: post.categoryId,
    categorySlug: post.category?.slug ?? post.categoryId,
    localityTags,
    localitySlugs: localityTags.map((t) => t.slug),
    severity: post.severity,
    location: post.location,
    coordinates: { lat: post.lat, lng: post.lng },
    timestamp: post.publishedAt.toISOString(),
    imageUrl: post.imageUrl ?? "",
    isBreaking: post.isBreaking,
    isLive: post.isLive,
    views: post.views,
    comments: post.comments,
    timeline: (post.timeline ?? []).map((t) => ({
      time: t.time,
      description: t.description,
    })),
  };
}

export function serializeCategory(category) {
  return {
    id: category.id,
    slug: category.slug,
    label: category.label,
  };
}
