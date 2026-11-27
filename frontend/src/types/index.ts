export type Role = "user" | "editor";

export type SubmissionStatus = "czeka na realizację" | "zatwierdzone" | "wrzucone na serwis" | "odrzucone";

export type SubmissionStatusCode = "PENDING" | "APPROVED" | "PUBLISHED" | "REJECTED";

export type ModerationStatus = "PENDING" | "APPROVED" | "PUBLISHED" | "REJECTED";

export type Severity = "low" | "medium" | "high" | "critical";

export type PortalBlockPosition = "left" | "right";

export type PortalBlockType =
  | "nav_link"
  | "widget_weather"
  | "widget_most_read"
  | "widget_events"
  | "widget_poll"
  | "ad_banner"
  | "magazine_cover";

export type MarketplaceAdType = "SELL" | "BUY" | "COMMUNITY";

export type MarketplaceAdStatus = "ACTIVE" | "RESERVED" | "SOLD" | "HIDDEN";

export type MarketplaceCondition =
  | "NEW"
  | "USED_LIKE_NEW"
  | "USED_GOOD"
  | "USED_FAIR"
  | "DAMAGED"
  | "NOT_APPLICABLE";

export type MarketplaceReportReason = "SPAM" | "FRAUD" | "ILLEGAL_CONTENT" | "DUPLICATE";

export type MarketplaceReportStatus = "PENDING" | "RESOLVED" | "DISMISSED";

export type NotificationType =
  | "SUBMISSION_RECEIVED"
  | "SUBMISSION_APPROVED"
  | "SUBMISSION_REJECTED"
  | "POST_PUBLISHED"
  | "CLASSIFIED_RECEIVED"
  | "CLASSIFIED_APPROVED"
  | "CLASSIFIED_REJECTED"
  | "BUSINESS_RECEIVED"
  | "BUSINESS_APPROVED"
  | "BUSINESS_REJECTED"
  | "SYSTEM";

export interface AuthUser {
  id: string;
  email: string;
  name?: string;
  role: Role;
}

export interface AuthSession {
  token: string;
  user: AuthUser;
}

export interface Category {
  id: string;
  slug: string;
  label: string;
}

export interface Locality {
  id: string;
  slug: string;
  label: string;
  aliases: string[];
}

export interface TimelineEntry {
  time: string;
  description: string;
}

export interface Post {
  id: string;
  slug: string;
  title: string;
  summary: string;
  content: string;
  category: string;
  categorySlug: string;
  localityTags: { slug: string; label: string }[];
  localitySlugs: string[];
  severity: Severity;
  location: string;
  coordinates: { lat: number; lng: number };
  timestamp: string;
  imageUrl: string;
  isBreaking: boolean;
  isLive: boolean;
  views: number;
  comments: number;
  timeline: TimelineEntry[];
  author?: PostAuthor;
  tags?: ContentTag[];
}

export interface PostAuthor {
  id?: string;
  slug?: string;
  name: string;
  initials: string;
  bio?: string;
  role?: string;
  avatarUrl?: string;
  postsCount?: number;
  joinedAt?: string;
}

export interface ContentTag {
  slug: string;
  label: string;
  postsCount?: number;
  description?: string;
}

export interface ContentComment {
  id: string;
  content: string;
  createdAt: string;
  user: MarketplacePublicUser | null;
}

export interface ContentReactionSummary {
  like: number;
  love: number;
  sad: number;
  angry: number;
  total: number;
  mine?: string;
  enabled: boolean;
}

export interface ContentCommunity {
  reactions: ContentReactionSummary;
  comments: ContentComment[];
  count: number;
}

export interface ContentAuthorPage {
  author: PostAuthor;
  posts: Post[];
}

export interface ContentTagPage {
  tag: ContentTag;
  posts: Post[];
}

export interface Submission {
  id: string;
  status: SubmissionStatus;
  statusCode: SubmissionStatusCode;
  date: string;
  time: string;
  locationName: string;
  description: string;
  name: string;
  email: string;
  phone: string;
  lat: number;
  lng: number;
  images: string[];
  articleLink?: string;
  rejectionNote?: string;
  userId: string;
  createdAt: string;
  user?: Pick<AuthUser, "id" | "name" | "email">;
}

export interface SubmissionPayload {
  name: string;
  email: string;
  phone: string;
  locationName: string;
  lat: number;
  lng: number;
  description: string;
  date: string;
  time: string;
  images: string[];
}

export interface ModerationItemBase {
  id: string;
  status: string;
  statusCode: ModerationStatus;
  rejectionNote?: string;
  createdAt: string;
  publishedAt?: string;
  user?: Pick<AuthUser, "id" | "name" | "email">;
}

export interface Classified extends ModerationItemBase {
  title: string;
  description: string;
  category: string;
  price?: string;
  location: string;
  contactPhone?: string;
  contactEmail?: string;
  isFeatured: boolean;
}

export interface BusinessListing extends ModerationItemBase {
  name: string;
  description: string;
  category: string;
  address: string;
  phone?: string;
  email?: string;
  website?: string;
  isPromoted: boolean;
}

export interface PortalBlock {
  id: string;
  position: PortalBlockPosition;
  type: PortalBlockType;
  title: string | null;
  label: string;
  href: string | null;
  iconKey: string | null;
  payload: Record<string, unknown> | null;
  sortOrder: number;
  isActive: boolean;
}

export interface NotificationPromptConfig {
  title: string;
  subtitle: string;
  instructionImageUrl: string | null;
  fabEnabled: boolean;
}

export interface SitePageSection {
  heading?: string;
  paragraphs: string[];
  list?: string[];
}

export interface SitePage {
  slug: string;
  title: string;
  description: string;
  sections: SitePageSection[];
  isPublished: boolean;
  updatedAt: string;
}

export interface AppNotification {
  id: string;
  type: NotificationType;
  title: string;
  message: string;
  link: string | null;
  isRead: boolean;
  readAt: string | null;
  createdAt: string;
  actor: { id: string; name: string; role: string } | null;
  refs: {
    submissionId: string | null;
    classifiedId: string | null;
    businessListingId: string | null;
    postId: string | null;
  };
}

export interface NotificationList {
  unreadCount: number;
  items: AppNotification[];
}

export interface EditorOverview {
  pending: number;
  approved: number;
  published: number;
  users: number;
  posts: number;
  classifiedsPending: number;
  businessPending: number;
}

export interface EditorSettings {
  id: string;
  userId: string;
  displayName: string | null;
  notifyOnSubmission: boolean;
  defaultCategoryId: string | null;
  emailSignature: string | null;
  updatedAt: string;
}

export interface MarketplaceCategory {
  id: string;
  name: string;
  icon: string;
  adsCount: number;
  createdAt?: string;
}

export interface MarketplacePublicUser {
  id: string;
  name: string;
  email: string;
  role: string;
  createdAt?: string;
}

export interface MarketplaceImage {
  id: string;
  url: string;
  sortOrder: number;
}

export interface MarketplaceComment {
  id: string;
  content: string;
  createdAt: string;
  user: MarketplacePublicUser | null;
}

export interface MarketplaceAd {
  id: string;
  title: string;
  description: string;
  price: number;
  isNegotiable: boolean;
  condition: MarketplaceCondition;
  city: string;
  lat: number | null;
  lng: number | null;
  categoryId: string;
  subcategory: string | null;
  userId: string;
  type: MarketplaceAdType;
  status: MarketplaceAdStatus;
  videoUrl: string | null;
  pickupPersonal: boolean;
  shippingAvailable: boolean;
  tags: string[];
  isPromoted: boolean;
  promotedUntil: string | null;
  promotionPlan: string | null;
  views: number;
  createdAt: string;
  updatedAt: string | null;
  category: MarketplaceCategory | null;
  user: MarketplacePublicUser | null;
  images: MarketplaceImage[];
  distanceKm?: number;
  comments?: MarketplaceComment[];
  reactions?: { id: string; userId: string; adId: string; type: string; createdAt: string }[];
  _count: {
    favorites: number;
    messages: number;
    reactions: number;
    comments: number;
    reports: number;
  };
}

export interface MarketplaceAdList {
  data: MarketplaceAd[];
  pagination: { total: number; page: number; limit: number; totalPages: number };
}

export interface MarketplaceAdDetail {
  data: MarketplaceAd;
  similarAds: MarketplaceAd[];
}

export interface MarketplaceConversation {
  userId: string;
  user: MarketplacePublicUser | null;
  lastMessage: string;
  createdAt: string;
  unreadCount: number;
  ad: MarketplaceAd | null;
}

export interface MarketplaceMessage {
  id: string;
  message: string;
  imageUrl?: string | null;
  isRead?: boolean;
  createdAt: string;
  sender: MarketplacePublicUser | null;
  receiver: MarketplacePublicUser | null;
  adId: string | null;
}

export interface MarketplaceReview {
  id: string;
  rating: number;
  comment: string | null;
  createdAt: string;
  reviewer: MarketplacePublicUser | null;
}

export interface MarketplaceSellerReviews {
  average: number;
  data: MarketplaceReview[];
}

export interface MarketplaceReport {
  id: string;
  reason: MarketplaceReportReason;
  status: MarketplaceReportStatus;
  note: string | null;
  createdAt: string;
  user: MarketplacePublicUser | null;
  ad: MarketplaceAd | null;
}

export interface MarketplaceAdFormValues {
  title: string;
  description: string;
  price: number;
  isNegotiable: boolean;
  condition: MarketplaceCondition;
  city: string;
  lat?: number;
  lng?: number;
  categoryId?: string;
  categoryName?: string;
  subcategory?: string;
  type: MarketplaceAdType;
  videoUrl?: string;
  pickupPersonal: boolean;
  shippingAvailable: boolean;
  tags: string[];
  images: string[];
  promotionPlan?: string;
  status?: MarketplaceAdStatus;
}

export type MarketplaceAdPayload = MarketplaceAdFormValues;

export interface HealthStatus {
  ok: boolean;
  database: boolean;
}

export interface ApiErrorPayload {
  error?: string;
  code?: string;
  details?: { field: string; message: string }[];
}
