import { z } from "zod";
import { getPrisma } from "../db.mjs";
import { createNotification, notifyEditors } from "../lib/workflow.mjs";

const DEFAULT_CATEGORIES = [
  ["Elektronika", "Smartphone"],
  ["Motoryzacja", "Car"],
  ["Dom i ogród", "Home"],
  ["Sport i hobby", "Bike"],
  ["Moda", "Shirt"],
  ["Dla dzieci", "Baby"],
  ["Nieruchomości", "Building"],
  ["Praca i usługi", "Briefcase"],
  ["Zaginione i znalezione", "Search"],
  ["Wymiana", "Repeat"],
  ["Społeczność", "Users"],
  ["Oddam za darmo", "Gift"],
];

const AD_TYPES = ["SELL", "BUY", "COMMUNITY"];
const AD_STATUSES = ["ACTIVE", "RESERVED", "SOLD", "HIDDEN"];
const CONDITIONS = ["NEW", "USED_LIKE_NEW", "USED_GOOD", "USED_FAIR", "DAMAGED", "NOT_APPLICABLE"];
const REPORT_REASONS = ["SPAM", "FRAUD", "ILLEGAL_CONTENT", "DUPLICATE"];

function toNumber(value) {
  if (value == null) return null;
  if (typeof value?.toNumber === "function") return value.toNumber();
  return Number(value);
}

function publicUser(user) {
  if (!user) return null;
  return {
    id: user.id,
    name: user.name,
    email: user.email,
    avatar: user.avatar ?? null,
    phone: user.phone ?? null,
    role: user.role,
    createdAt: user.createdAt?.toISOString?.() ?? user.createdAt,
  };
}

export function calculateDistanceKm(lat1, lon1, lat2, lon2) {
  const R = 6371;
  const dLat = (lat2 - lat1) * (Math.PI / 180);
  const dLon = (lon2 - lon1) * (Math.PI / 180);
  const a =
    Math.sin(dLat / 2) ** 2 +
    Math.cos(lat1 * (Math.PI / 180)) *
      Math.cos(lat2 * (Math.PI / 180)) *
      Math.sin(dLon / 2) ** 2;
  return Number((R * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a))).toFixed(1));
}

function cityCoordinates(city = "") {
  const c = city.toLowerCase().trim();
  if (c.includes("biłgor") || c.includes("bilgor")) return { lat: 50.541, lng: 22.722 };
  if (c.includes("frampol")) return { lat: 50.675, lng: 22.67 };
  if (c.includes("tarnogr")) return { lat: 50.361, lng: 22.742 };
  if (c.includes("józef") || c.includes("jozef")) return { lat: 50.481, lng: 23.055 };
  if (c.includes("lublin")) return { lat: 51.2465, lng: 22.5684 };
  if (c.includes("warsz")) return { lat: 52.2297, lng: 21.0122 };
  if (c.includes("krak")) return { lat: 50.0647, lng: 19.945 };
  return { lat: 50.541, lng: 22.722 };
}

function serializeCategory(c) {
  return {
    id: c.id,
    name: c.name,
    icon: c.icon,
    adsCount: c._count?.ads ?? 0,
    createdAt: c.createdAt?.toISOString?.(),
  };
}

function serializeAd(ad, opts = {}) {
  const count = ad._count ?? {};
  const base = {
    id: ad.id,
    title: ad.title,
    description: ad.description,
    price: toNumber(ad.price) ?? 0,
    isNegotiable: ad.isNegotiable,
    is_negotiable: ad.isNegotiable,
    condition: ad.condition,
    city: ad.city,
    lat: ad.lat,
    lng: ad.lng,
    categoryId: ad.categoryId,
    category_id: ad.categoryId,
    subcategory: ad.subcategory,
    userId: ad.userId,
    user_id: ad.userId,
    type: ad.type,
    status: ad.status,
    videoUrl: ad.videoUrl,
    video_url: ad.videoUrl,
    pickupPersonal: ad.pickupPersonal,
    pickup_personal: ad.pickupPersonal,
    shippingAvailable: ad.shippingAvailable,
    shipping_available: ad.shippingAvailable,
    tags: ad.tags ?? [],
    isPromoted: ad.isPromoted,
    is_promoted: ad.isPromoted,
    promotedUntil: ad.promotedUntil?.toISOString?.() ?? null,
    promoted_until: ad.promotedUntil?.toISOString?.() ?? null,
    promotionPlan: ad.promotionPlan,
    promotion_plan: ad.promotionPlan,
    views: ad.views,
    createdAt: ad.createdAt.toISOString(),
    created_at: ad.createdAt.toISOString(),
    updatedAt: ad.updatedAt?.toISOString?.(),
    updated_at: ad.updatedAt?.toISOString?.(),
    category: ad.category ? serializeCategory(ad.category) : null,
    user: publicUser(ad.user),
    images: (ad.images ?? []).map((img) => ({ id: img.id, url: img.url, sortOrder: img.sortOrder })),
    _count: {
      favorites: count.favorites ?? 0,
      messages: count.messages ?? 0,
      reactions: count.reactions ?? 0,
      comments: count.comments ?? 0,
      reports: count.reports ?? 0,
    },
  };
  if (opts.userLat && opts.userLng && ad.lat != null && ad.lng != null) {
    base.distanceKm = calculateDistanceKm(Number(opts.userLat), Number(opts.userLng), ad.lat, ad.lng);
  }
  return base;
}

async function ensureMarketplaceCategories(prisma) {
  await prisma.marketplaceCategory.createMany({
    data: DEFAULT_CATEGORIES.map(([name, icon], index) => ({ name, icon, sortOrder: index })),
    skipDuplicates: true,
  });
}

function authOrNull(req) {
  return req.auth?.userId ? req.auth : null;
}

const AdCreateSchema = z.object({
  title: z.string().trim().min(5).max(120),
  description: z.string().trim().min(20).max(10000),
  price: z.coerce.number().min(0).max(99999999),
  isNegotiable: z.boolean().optional(),
  is_negotiable: z.boolean().optional(),
  condition: z.enum(CONDITIONS).optional(),
  city: z.string().trim().min(2).max(100),
  lat: z.coerce.number().optional(),
  lng: z.coerce.number().optional(),
  categoryId: z.string().optional(),
  category_id: z.string().optional(),
  categoryName: z.string().optional(),
  subcategory: z.string().trim().max(80).optional(),
  type: z.enum(AD_TYPES).optional(),
  videoUrl: z.string().url().optional().or(z.literal("")),
  video_url: z.string().url().optional().or(z.literal("")),
  pickupPersonal: z.boolean().optional(),
  pickup_personal: z.boolean().optional(),
  shippingAvailable: z.boolean().optional(),
  shipping_available: z.boolean().optional(),
  tags: z.array(z.string().trim().max(40)).optional(),
  images: z.array(z.string().min(1)).max(10).optional(),
  promotionPlan: z.string().max(40).optional(),
  paymentRef: z.string().max(120).optional(),
});

const AdUpdateSchema = AdCreateSchema.partial().extend({
  status: z.enum(AD_STATUSES).optional(),
  isPromoted: z.boolean().optional(),
  is_promoted: z.boolean().optional(),
});

function generateTags(data, category) {
  const manual = data.tags ?? [];
  const words = `${data.title ?? ""} ${category?.name ?? ""}`
    .toLowerCase()
    .replace(/[^a-ząćęłńóśźż0-9\s-]/gi, " ")
    .split(/\s+/)
    .filter((w) => w.length > 3)
    .slice(0, 8)
    .map((w) => (w.startsWith("#") ? w : `#${w}`));
  return Array.from(new Set([...manual, ...words])).slice(0, 16);
}

async function resolveCategory(prisma, data) {
  await ensureMarketplaceCategories(prisma);
  if (data.categoryId || data.category_id) {
    const id = data.categoryId ?? data.category_id;
    const existing = await prisma.marketplaceCategory.findUnique({ where: { id } });
    if (existing) return existing;
  }
  const name = data.categoryName || "Społeczność";
  return prisma.marketplaceCategory.upsert({
    where: { name },
    create: { name, icon: "Tag", sortOrder: 999 },
    update: {},
  });
}

export async function handleMarketplaceCategories(_req, res) {
  const prisma = getPrisma();
  await ensureMarketplaceCategories(prisma);
  const categories = await prisma.marketplaceCategory.findMany({
    include: { _count: { select: { ads: { where: { status: "ACTIVE" } } } } },
    orderBy: [{ sortOrder: "asc" }, { name: "asc" }],
  });
  res.json(categories.map(serializeCategory));
}

export async function handleMarketplaceCreateCategory(req, res) {
  const parsed = z.object({ name: z.string().min(2), icon: z.string().optional() }).safeParse(req.body);
  if (!parsed.success) return res.status(400).json({ error: "Błąd walidacji", code: "VALIDATION_ERROR" });
  const prisma = getPrisma();
  const cat = await prisma.marketplaceCategory.create({ data: { name: parsed.data.name.trim(), icon: parsed.data.icon ?? "Tag" } });
  res.status(201).json(serializeCategory(cat));
}

export async function handleMarketplaceListAds(req, res) {
  const prisma = getPrisma();
  await ensureMarketplaceCategories(prisma);
  const q = req.query;
  const where = {};
  const isEditor = req.auth?.role === "EDITOR";
  if (q.status && isEditor) where.status = String(q.status);
  else where.status = { in: ["ACTIVE", "RESERVED", "SOLD"] };
  if (q.type && AD_TYPES.includes(String(q.type))) where.type = String(q.type);
  if (q.category) where.categoryId = String(q.category);
  if (q.city) where.city = { contains: String(q.city), mode: "insensitive" };
  if (q.condition && CONDITIONS.includes(String(q.condition))) where.condition = String(q.condition);
  if (q.minPrice || q.maxPrice) {
    where.price = {};
    if (q.minPrice) where.price.gte = Number(q.minPrice);
    if (q.maxPrice) where.price.lte = Number(q.maxPrice);
  }
  if (q.hasImage === "true") where.images = { some: {} };
  if (q.search) {
    const search = String(q.search).trim();
    where.OR = [
      { title: { contains: search, mode: "insensitive" } },
      { description: { contains: search, mode: "insensitive" } },
      { city: { contains: search, mode: "insensitive" } },
      { tags: { has: search.startsWith("#") ? search : `#${search.toLowerCase()}` } },
    ];
  }

  const sortBy = String(q.sortBy ?? "newest");
  const orderBy = [
    { isPromoted: "desc" },
    sortBy === "cheapest" ? { price: "asc" } : sortBy === "most_expensive" ? { price: "desc" } : sortBy === "views" ? { views: "desc" } : { createdAt: "desc" },
  ];

  const take = Math.min(Number(q.limit ?? 60), 100);
  const page = Math.max(Number(q.page ?? 1), 1);
  const skip = (page - 1) * take;

  const [items, total] = await Promise.all([
    prisma.marketplaceAd.findMany({
      where,
      include: {
        category: true,
        user: true,
        images: { orderBy: { sortOrder: "asc" } },
        _count: { select: { favorites: true, messages: true, reactions: true, comments: true, reports: true } },
      },
      orderBy,
      take,
      skip,
    }),
    prisma.marketplaceAd.count({ where }),
  ]);

  let data = items.map((ad) => serializeAd(ad, { userLat: q.userLat, userLng: q.userLng }));
  if (q.userLat && q.userLng && q.radius) {
    const radius = Number(q.radius);
    data = data.filter((ad) => ad.distanceKm == null || ad.distanceKm <= radius);
  }

  res.json({ data, pagination: { total, page, limit: take, totalPages: Math.ceil(total / take) } });
}

export async function handleMarketplaceAutocomplete(req, res) {
  const q = String(req.query.q ?? "").trim();
  if (!q) return res.json([]);
  const prisma = getPrisma();
  const items = await prisma.marketplaceAd.findMany({
    where: {
      status: "ACTIVE",
      OR: [
        { title: { contains: q, mode: "insensitive" } },
        { city: { contains: q, mode: "insensitive" } },
        { tags: { has: q.startsWith("#") ? q : `#${q.toLowerCase()}` } },
      ],
    },
    select: { title: true, city: true, tags: true },
    take: 10,
  });
  const suggestions = new Set();
  for (const item of items) {
    suggestions.add(item.title);
    suggestions.add(item.city);
    for (const tag of item.tags ?? []) suggestions.add(tag);
  }
  res.json(Array.from(suggestions).slice(0, 10));
}

export async function handleMarketplaceMyAds(req, res) {
  const prisma = getPrisma();
  const items = await prisma.marketplaceAd.findMany({
    where: { userId: req.auth.userId },
    include: {
      category: true,
      user: true,
      images: { orderBy: { sortOrder: "asc" } },
      _count: { select: { favorites: true, messages: true, reactions: true, comments: true, reports: true } },
    },
    orderBy: { createdAt: "desc" },
  });
  res.json(items.map(serializeAd));
}

export async function handleMarketplaceGetAd(req, res) {
  const prisma = getPrisma();
  const ad = await prisma.marketplaceAd.findUnique({
    where: { id: req.params.id },
    include: {
      category: true,
      user: true,
      images: { orderBy: { sortOrder: "asc" } },
      comments: { include: { user: true }, orderBy: { createdAt: "desc" }, take: 20 },
      reactions: true,
      _count: { select: { favorites: true, messages: true, reactions: true, comments: true, reports: true } },
    },
  });
  if (!ad || (ad.status === "HIDDEN" && req.auth?.role !== "EDITOR" && req.auth?.userId !== ad.userId)) {
    return res.status(404).json({ error: "Ogłoszenie nie istnieje", code: "NOT_FOUND" });
  }
  await prisma.marketplaceAd.update({ where: { id: ad.id }, data: { views: { increment: 1 } } });

  const similar = await prisma.marketplaceAd.findMany({
    where: { id: { not: ad.id }, categoryId: ad.categoryId, status: "ACTIVE" },
    include: { category: true, user: true, images: { orderBy: { sortOrder: "asc" } }, _count: { select: { favorites: true, messages: true, reactions: true, comments: true, reports: true } } },
    orderBy: [{ isPromoted: "desc" }, { createdAt: "desc" }],
    take: 4,
  });

  const serialized = serializeAd({ ...ad, views: ad.views + 1 });
  serialized.comments = (ad.comments ?? []).map((c) => ({ id: c.id, content: c.content, createdAt: c.createdAt.toISOString(), user: publicUser(c.user) }));
  serialized.reactions = ad.reactions ?? [];
  res.json({ data: serialized, similarAds: similar.map(serializeAd) });
}

export async function handleMarketplaceCreateAd(req, res) {
  const parsed = AdCreateSchema.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({ error: "Błąd walidacji ogłoszenia", code: "VALIDATION_ERROR", details: parsed.error.errors });
  const prisma = getPrisma();
  const data = parsed.data;
  const category = await resolveCategory(prisma, data);
  const coords = data.lat != null && data.lng != null ? { lat: data.lat, lng: data.lng } : cityCoordinates(data.city);
  const tags = generateTags(data, category);
  const promotedUntil = data.promotionPlan
    ? new Date(Date.now() + (data.promotionPlan === "VIP_30D" ? 30 : 7) * 24 * 60 * 60 * 1000)
    : null;

  const ad = await prisma.marketplaceAd.create({
    data: {
      title: data.title,
      description: data.description,
      price: data.price,
      isNegotiable: data.isNegotiable ?? data.is_negotiable ?? false,
      condition: data.condition ?? (data.type === "COMMUNITY" ? "NOT_APPLICABLE" : "USED_GOOD"),
      city: data.city,
      lat: coords.lat,
      lng: coords.lng,
      categoryId: category.id,
      subcategory: data.subcategory || null,
      userId: req.auth.userId,
      type: data.type ?? "SELL",
      videoUrl: data.videoUrl || data.video_url || null,
      pickupPersonal: data.pickupPersonal ?? data.pickup_personal ?? true,
      shippingAvailable: data.shippingAvailable ?? data.shipping_available ?? false,
      tags,
      isPromoted: Boolean(data.promotionPlan),
      promotionPlan: data.promotionPlan ?? null,
      promotedUntil,
      images: { create: (data.images ?? []).slice(0, 10).map((url, sortOrder) => ({ url, sortOrder })) },
    },
    include: { category: true, user: true, images: true, _count: { select: { favorites: true, messages: true, reactions: true, comments: true, reports: true } } },
  });

  await notifyEditors(prisma, {
    actorId: req.auth.userId,
    type: "SYSTEM",
    title: "Nowe ogłoszenie w marketplace",
    message: ad.title,
    link: `/ads/${ad.id}`,
  });
  res.status(201).json(serializeAd(ad));
}

async function requireAdOwnerOrEditor(req, res, prisma) {
  const ad = await prisma.marketplaceAd.findUnique({ where: { id: req.params.id } });
  if (!ad) {
    res.status(404).json({ error: "Ogłoszenie nie istnieje", code: "NOT_FOUND" });
    return null;
  }
  if (ad.userId !== req.auth.userId && req.auth.role !== "EDITOR") {
    res.status(403).json({ error: "Brak dostępu", code: "FORBIDDEN" });
    return null;
  }
  return ad;
}

export async function handleMarketplaceUpdateAd(req, res) {
  const parsed = AdUpdateSchema.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({ error: "Błąd walidacji", code: "VALIDATION_ERROR", details: parsed.error.errors });
  const prisma = getPrisma();
  const existing = await requireAdOwnerOrEditor(req, res, prisma);
  if (!existing) return;
  const data = parsed.data;
  const update = {};
  for (const [src, dst = src] of [["title"], ["description"], ["price"], ["condition"], ["city"], ["lat"], ["lng"], ["subcategory"], ["type"], ["status"], ["tags"]]) {
    if (data[src] !== undefined) update[dst] = data[src];
  }
  if (data.isNegotiable !== undefined || data.is_negotiable !== undefined) update.isNegotiable = data.isNegotiable ?? data.is_negotiable;
  if (data.videoUrl !== undefined || data.video_url !== undefined) update.videoUrl = (data.videoUrl ?? data.video_url) || null;
  if (data.pickupPersonal !== undefined || data.pickup_personal !== undefined) update.pickupPersonal = data.pickupPersonal ?? data.pickup_personal;
  if (data.shippingAvailable !== undefined || data.shipping_available !== undefined) update.shippingAvailable = data.shippingAvailable ?? data.shipping_available;
  if (data.isPromoted !== undefined || data.is_promoted !== undefined) update.isPromoted = data.isPromoted ?? data.is_promoted;
  if (data.categoryId || data.category_id || data.categoryName) update.categoryId = (await resolveCategory(prisma, data)).id;

  const ad = await prisma.marketplaceAd.update({
    where: { id: existing.id },
    data: {
      ...update,
      ...(data.images ? { images: { deleteMany: {}, create: data.images.slice(0, 10).map((url, sortOrder) => ({ url, sortOrder })) } } : {}),
    },
    include: { category: true, user: true, images: true, _count: { select: { favorites: true, messages: true, reactions: true, comments: true, reports: true } } },
  });
  res.json(serializeAd(ad));
}

export async function handleMarketplaceDeleteAd(req, res) {
  const prisma = getPrisma();
  const existing = await requireAdOwnerOrEditor(req, res, prisma);
  if (!existing) return;
  await prisma.marketplaceAd.delete({ where: { id: existing.id } });
  res.json({ ok: true });
}

export async function handleMarketplaceReserveAd(req, res) {
  const prisma = getPrisma();
  const ad = await prisma.marketplaceAd.findUnique({ where: { id: req.params.id }, include: { user: true } });
  if (!ad) return res.status(404).json({ error: "Ogłoszenie nie istnieje", code: "NOT_FOUND" });
  const nextStatus = ad.status === "RESERVED" ? "ACTIVE" : "RESERVED";
  const updated = await prisma.marketplaceAd.update({
    where: { id: ad.id },
    data: { status: nextStatus },
    include: { category: true, user: true, images: true, _count: { select: { favorites: true, messages: true, reactions: true, comments: true, reports: true } } },
  });
  if (ad.userId !== req.auth.userId) {
    await createNotification(prisma, {
      userId: ad.userId,
      actorId: req.auth.userId,
      type: "SYSTEM",
      title: nextStatus === "RESERVED" ? "Oferta została zarezerwowana" : "Rezerwacja została anulowana",
      message: ad.title,
      link: `/ads/${ad.id}`,
    });
  }
  res.json(serializeAd(updated));
}

export async function handleMarketplacePromoteAd(req, res) {
  const prisma = getPrisma();
  const existing = await requireAdOwnerOrEditor(req, res, prisma);
  if (!existing) return;
  const plan = req.body?.plan || "VIP_30D";
  const days = plan === "VIP_30D" ? 30 : 7;
  const promotedUntil = new Date(Date.now() + days * 24 * 60 * 60 * 1000);
  const updated = await prisma.marketplaceAd.update({
    where: { id: existing.id },
    data: { isPromoted: true, promotionPlan: plan, promotedUntil },
    include: { category: true, user: true, images: true, _count: { select: { favorites: true, messages: true, reactions: true, comments: true, reports: true } } },
  });
  res.json(serializeAd(updated));
}

export async function handleMarketplaceFavorites(req, res) {
  const prisma = getPrisma();
  const items = await prisma.marketplaceFavorite.findMany({
    where: { userId: req.auth.userId },
    include: { ad: { include: { category: true, user: true, images: true, _count: { select: { favorites: true, messages: true, reactions: true, comments: true, reports: true } } } } },
    orderBy: { createdAt: "desc" },
  });
  res.json(items.map((f) => serializeAd(f.ad)));
}

export async function handleMarketplaceToggleFavorite(req, res) {
  const prisma = getPrisma();
  const where = { userId_adId: { userId: req.auth.userId, adId: req.params.id } };
  const existing = await prisma.marketplaceFavorite.findUnique({ where });
  if (existing) {
    await prisma.marketplaceFavorite.delete({ where });
    return res.json({ isFavorite: false });
  }
  await prisma.marketplaceFavorite.create({ data: { userId: req.auth.userId, adId: req.params.id } });
  res.json({ isFavorite: true });
}

export async function handleMarketplaceSendMessage(req, res) {
  const parsed = z.object({ receiverId: z.string().optional(), receiver_id: z.string().optional(), adId: z.string().optional(), ad_id: z.string().optional(), message: z.string().min(1).max(5000), imageUrl: z.string().url().optional(), image_url: z.string().url().optional() }).safeParse(req.body);
  if (!parsed.success) return res.status(400).json({ error: "Błąd walidacji", code: "VALIDATION_ERROR" });
  const prisma = getPrisma();
  const data = parsed.data;
  let receiverId = data.receiverId ?? data.receiver_id;
  const adId = data.adId ?? data.ad_id ?? null;
  if (!receiverId && adId) {
    const ad = await prisma.marketplaceAd.findUnique({ where: { id: adId } });
    receiverId = ad?.userId;
  }
  if (!receiverId) return res.status(400).json({ error: "Brak odbiorcy", code: "NO_RECEIVER" });
  const msg = await prisma.marketplaceMessage.create({ data: { senderId: req.auth.userId, receiverId, adId, message: data.message, imageUrl: data.imageUrl ?? data.image_url ?? null }, include: { sender: true, receiver: true, ad: true } });
  await createNotification(prisma, { userId: receiverId, actorId: req.auth.userId, type: "SYSTEM", title: "Nowa wiadomość", message: data.message.slice(0, 140), link: "/messages" });
  res.status(201).json({ id: msg.id, message: msg.message, createdAt: msg.createdAt.toISOString(), sender: publicUser(msg.sender), receiver: publicUser(msg.receiver), adId: msg.adId });
}

export async function handleMarketplaceConversations(req, res) {
  const prisma = getPrisma();
  const messages = await prisma.marketplaceMessage.findMany({
    where: { OR: [{ senderId: req.auth.userId }, { receiverId: req.auth.userId }] },
    include: { sender: true, receiver: true, ad: { include: { images: true } } },
    orderBy: { createdAt: "desc" },
    take: 100,
  });
  const map = new Map();
  for (const m of messages) {
    const other = m.senderId === req.auth.userId ? m.receiver : m.sender;
    if (!map.has(other.id)) map.set(other.id, { user: publicUser(other), lastMessage: m.message, createdAt: m.createdAt.toISOString(), ad: m.ad ? serializeAd({ ...m.ad, category: null, user: null, _count: {}, images: m.ad.images }) : null });
  }
  res.json(Array.from(map.values()));
}

export async function handleMarketplaceMessagesWithUser(req, res) {
  const prisma = getPrisma();
  const otherId = req.params.userId;
  const messages = await prisma.marketplaceMessage.findMany({
    where: { OR: [{ senderId: req.auth.userId, receiverId: otherId }, { senderId: otherId, receiverId: req.auth.userId }] },
    include: { sender: true, receiver: true, ad: true },
    orderBy: { createdAt: "asc" },
  });
  await prisma.marketplaceMessage.updateMany({ where: { senderId: otherId, receiverId: req.auth.userId, isRead: false }, data: { isRead: true } });
  res.json(messages.map((m) => ({ id: m.id, message: m.message, imageUrl: m.imageUrl, isRead: m.isRead, createdAt: m.createdAt.toISOString(), sender: publicUser(m.sender), receiver: publicUser(m.receiver), adId: m.adId })));
}

export async function handleMarketplaceSellerReviews(req, res) {
  const prisma = getPrisma();
  const reviews = await prisma.marketplaceReview.findMany({ where: { sellerId: req.params.sellerId }, include: { reviewer: true }, orderBy: { createdAt: "desc" } });
  const avg = reviews.length ? reviews.reduce((sum, r) => sum + r.rating, 0) / reviews.length : 0;
  res.json({ average: Number(avg.toFixed(2)), data: reviews.map((r) => ({ id: r.id, rating: r.rating, comment: r.comment, createdAt: r.createdAt.toISOString(), reviewer: publicUser(r.reviewer) })) });
}

export async function handleMarketplaceCreateReview(req, res) {
  const parsed = z.object({ sellerId: z.string().optional(), seller_id: z.string().optional(), rating: z.coerce.number().int().min(1).max(5), comment: z.string().max(1000).optional() }).safeParse(req.body);
  if (!parsed.success) return res.status(400).json({ error: "Błąd walidacji", code: "VALIDATION_ERROR" });
  const prisma = getPrisma();
  const sellerId = parsed.data.sellerId ?? parsed.data.seller_id;
  if (!sellerId || sellerId === req.auth.userId) return res.status(400).json({ error: "Nieprawidłowy sprzedawca", code: "INVALID_SELLER" });
  const review = await prisma.marketplaceReview.create({ data: { sellerId, reviewerId: req.auth.userId, rating: parsed.data.rating, comment: parsed.data.comment || "★★★★★ Polecam." }, include: { reviewer: true } });
  res.status(201).json({ id: review.id, rating: review.rating, comment: review.comment, createdAt: review.createdAt.toISOString(), reviewer: publicUser(review.reviewer) });
}

export async function handleMarketplaceCreateReport(req, res) {
  const parsed = z.object({ adId: z.string().optional(), ad_id: z.string().optional(), reason: z.enum(REPORT_REASONS), note: z.string().max(2000).optional() }).safeParse(req.body);
  if (!parsed.success) return res.status(400).json({ error: "Błąd walidacji", code: "VALIDATION_ERROR" });
  const prisma = getPrisma();
  const adId = parsed.data.adId ?? parsed.data.ad_id;
  const report = await prisma.marketplaceReport.create({ data: { adId, userId: req.auth.userId, reason: parsed.data.reason, note: parsed.data.note ?? null } });
  await notifyEditors(prisma, { actorId: req.auth.userId, type: "SYSTEM", title: "Nowe zgłoszenie naruszenia", message: parsed.data.reason, link: "/editor/reports" });
  res.status(201).json({ id: report.id, status: report.status });
}

export async function handleMarketplaceListReports(_req, res) {
  const prisma = getPrisma();
  const reports = await prisma.marketplaceReport.findMany({ include: { user: true, ad: { include: { user: true } } }, orderBy: { createdAt: "desc" } });
  res.json(reports.map((r) => ({ id: r.id, reason: r.reason, status: r.status, note: r.note, createdAt: r.createdAt.toISOString(), user: publicUser(r.user), ad: r.ad ? serializeAd({ ...r.ad, category: null, images: [], _count: {} }) : null })));
}

export async function handleMarketplaceUpdateReport(req, res) {
  const parsed = z.object({ status: z.enum(["PENDING", "RESOLVED", "DISMISSED"]), hideAd: z.boolean().optional() }).safeParse(req.body);
  if (!parsed.success) return res.status(400).json({ error: "Błąd walidacji", code: "VALIDATION_ERROR" });
  const prisma = getPrisma();
  const report = await prisma.marketplaceReport.update({ where: { id: req.params.id }, data: { status: parsed.data.status }, include: { ad: true } });
  if (parsed.data.hideAd && report.adId) await prisma.marketplaceAd.update({ where: { id: report.adId }, data: { status: "HIDDEN" } });
  res.json({ id: report.id, status: report.status });
}

export async function handleMarketplaceReact(req, res) {
  const parsed = z.object({ type: z.string().min(1).max(20).default("LIKE") }).safeParse(req.body ?? {});
  const prisma = getPrisma();
  const ad = await prisma.marketplaceAd.findUnique({ where: { id: req.params.id } });
  if (!ad) return res.status(404).json({ error: "Ogłoszenie nie istnieje", code: "NOT_FOUND" });
  if (ad.type !== "COMMUNITY") {
    return res.status(400).json({ error: "Reakcje są dostępne tylko przy ogłoszeniach grzecznościowych", code: "REACTIONS_DISABLED" });
  }
  const reaction = await prisma.marketplaceAdReaction.upsert({
    where: { userId_adId: { userId: req.auth.userId, adId: req.params.id } },
    create: { userId: req.auth.userId, adId: req.params.id, type: parsed.success ? parsed.data.type : "LIKE" },
    update: { type: parsed.success ? parsed.data.type : "LIKE" },
  });
  res.json(reaction);
}

export async function handleMarketplaceComment(req, res) {
  const parsed = z.object({ content: z.string().min(1).max(2000) }).safeParse(req.body);
  if (!parsed.success) return res.status(400).json({ error: "Błąd walidacji", code: "VALIDATION_ERROR" });
  const prisma = getPrisma();
  const ad = await prisma.marketplaceAd.findUnique({ where: { id: req.params.id } });
  if (!ad) return res.status(404).json({ error: "Ogłoszenie nie istnieje", code: "NOT_FOUND" });
  if (ad.type !== "COMMUNITY") {
    return res.status(400).json({ error: "Komentarze są dostępne tylko przy ogłoszeniach grzecznościowych", code: "COMMENTS_DISABLED" });
  }
  const comment = await prisma.marketplaceAdComment.create({ data: { userId: req.auth.userId, adId: req.params.id, content: parsed.data.content }, include: { user: true } });
  res.status(201).json({ id: comment.id, content: comment.content, createdAt: comment.createdAt.toISOString(), user: publicUser(comment.user) });
}

export async function handleMarketplaceFollow(req, res) {
  const prisma = getPrisma();
  if (req.params.userId === req.auth.userId) return res.status(400).json({ error: "Nie możesz obserwować siebie", code: "INVALID_FOLLOW" });
  await prisma.marketplaceUserFollow.upsert({ where: { followerId_followingId: { followerId: req.auth.userId, followingId: req.params.userId } }, create: { followerId: req.auth.userId, followingId: req.params.userId }, update: {} });
  res.json({ following: true });
}

export async function handleMarketplaceUnfollow(req, res) {
  const prisma = getPrisma();
  await prisma.marketplaceUserFollow.delete({ where: { followerId_followingId: { followerId: req.auth.userId, followingId: req.params.userId } } }).catch(() => {});
  res.json({ following: false });
}
