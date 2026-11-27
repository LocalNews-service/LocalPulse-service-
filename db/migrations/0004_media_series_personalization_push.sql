-- Wideo/audio, programy redakcyjne, personalizacja, Web Push i A/B testy.

-- CreateEnum
CREATE TYPE "MediaKind" AS ENUM ('VIDEO', 'AUDIO');

-- AlterTable
ALTER TABLE "Post" ADD COLUMN "mediaUrl" TEXT;
ALTER TABLE "Post" ADD COLUMN "mediaKind" "MediaKind";
ALTER TABLE "Post" ADD COLUMN "mediaDuration" INTEGER;
ALTER TABLE "Post" ADD COLUMN "seriesId" TEXT;

-- CreateTable
CREATE TABLE "Series" (
    "id" TEXT NOT NULL,
    "slug" TEXT NOT NULL,
    "title" TEXT NOT NULL,
    "description" TEXT NOT NULL DEFAULT '',
    "kind" "MediaKind" NOT NULL DEFAULT 'AUDIO',
    "coverUrl" TEXT,
    "feedUrl" TEXT,
    "isActive" BOOLEAN NOT NULL DEFAULT true,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP(3) NOT NULL,

    CONSTRAINT "Series_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "SeriesSubscription" (
    "id" TEXT NOT NULL,
    "seriesId" TEXT NOT NULL,
    "userId" TEXT,
    "email" TEXT,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "SeriesSubscription_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "ReaderPreference" (
    "id" TEXT NOT NULL,
    "userId" TEXT,
    "visitorId" TEXT,
    "categorySlug" TEXT NOT NULL,
    "weight" INTEGER NOT NULL DEFAULT 1,
    "updatedAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "ReaderPreference_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "ReaderPreference_owner_check" CHECK ("userId" IS NOT NULL OR "visitorId" IS NOT NULL)
);

CREATE TABLE "PushSubscription" (
    "id" TEXT NOT NULL,
    "userId" TEXT NOT NULL,
    "endpoint" TEXT NOT NULL,
    "p256dh" TEXT NOT NULL,
    "auth" TEXT NOT NULL,
    "lat" DOUBLE PRECISION,
    "lng" DOUBLE PRECISION,
    "radiusKm" DOUBLE PRECISION NOT NULL DEFAULT 15,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "lastSeenAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "PushSubscription_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "AbExperiment" (
    "id" TEXT NOT NULL,
    "key" TEXT NOT NULL,
    "name" TEXT NOT NULL,
    "surface" TEXT NOT NULL,
    "variants" JSONB NOT NULL,
    "trafficPercent" INTEGER NOT NULL DEFAULT 100,
    "isActive" BOOLEAN NOT NULL DEFAULT true,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "AbExperiment_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "AbAssignment" (
    "id" TEXT NOT NULL,
    "experimentId" TEXT NOT NULL,
    "visitorId" TEXT NOT NULL,
    "variant" TEXT NOT NULL,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "AbAssignment_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "AbEvent" (
    "id" TEXT NOT NULL,
    "experimentId" TEXT NOT NULL,
    "variant" TEXT NOT NULL,
    "visitorId" TEXT NOT NULL,
    "event" TEXT NOT NULL,
    "value" DOUBLE PRECISION,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "AbEvent_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "WebVital" (
    "id" TEXT NOT NULL,
    "metric" TEXT NOT NULL,
    "value" DOUBLE PRECISION NOT NULL,
    "rating" TEXT NOT NULL DEFAULT 'good',
    "path" TEXT NOT NULL,
    "deviceType" TEXT NOT NULL DEFAULT 'desktop',
    "connection" TEXT NOT NULL DEFAULT '',
    "visitorId" TEXT,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "WebVital_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "SiteSession" (
    "id" TEXT NOT NULL,
    "deviceType" TEXT NOT NULL DEFAULT 'desktop',
    "startedAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "SiteSession_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "JsError" (
    "id" TEXT NOT NULL,
    "message" TEXT NOT NULL,
    "source" TEXT NOT NULL DEFAULT '',
    "stack" TEXT NOT NULL DEFAULT '',
    "path" TEXT NOT NULL DEFAULT '/',
    "deviceType" TEXT NOT NULL DEFAULT 'desktop',
    "sessionId" TEXT NOT NULL,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "JsError_pkey" PRIMARY KEY ("id")
);

-- CreateIndex
CREATE UNIQUE INDEX "Series_slug_key" ON "Series"("slug");
CREATE UNIQUE INDEX "SeriesSubscription_series_user_key" ON "SeriesSubscription"("seriesId", "userId");
CREATE UNIQUE INDEX "SeriesSubscription_series_email_key" ON "SeriesSubscription"("seriesId", "email");
CREATE UNIQUE INDEX "ReaderPreference_user_category_key" ON "ReaderPreference"("userId", "categorySlug");
CREATE UNIQUE INDEX "ReaderPreference_visitor_category_key" ON "ReaderPreference"("visitorId", "categorySlug");
CREATE UNIQUE INDEX "PushSubscription_endpoint_key" ON "PushSubscription"("endpoint");
CREATE INDEX "PushSubscription_user_idx" ON "PushSubscription"("userId");
CREATE UNIQUE INDEX "AbExperiment_key_key" ON "AbExperiment"("key");
CREATE UNIQUE INDEX "AbAssignment_experiment_visitor_key" ON "AbAssignment"("experimentId", "visitorId");
CREATE INDEX "AbEvent_experiment_variant_idx" ON "AbEvent"("experimentId", "variant");
CREATE INDEX "WebVital_metric_created_idx" ON "WebVital"("metric", "createdAt");
CREATE INDEX "SiteSession_started_idx" ON "SiteSession"("startedAt");
CREATE INDEX "JsError_session_created_idx" ON "JsError"("sessionId", "createdAt");
CREATE INDEX "Post_series_idx" ON "Post"("seriesId");

-- AddForeignKey
ALTER TABLE "Post" ADD CONSTRAINT "Post_seriesId_fkey" FOREIGN KEY ("seriesId") REFERENCES "Series"("id") ON DELETE SET NULL ON UPDATE CASCADE;
ALTER TABLE "SeriesSubscription" ADD CONSTRAINT "SeriesSubscription_seriesId_fkey" FOREIGN KEY ("seriesId") REFERENCES "Series"("id") ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "AbAssignment" ADD CONSTRAINT "AbAssignment_experimentId_fkey" FOREIGN KEY ("experimentId") REFERENCES "AbExperiment"("id") ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "AbEvent" ADD CONSTRAINT "AbEvent_experimentId_fkey" FOREIGN KEY ("experimentId") REFERENCES "AbExperiment"("id") ON DELETE CASCADE ON UPDATE CASCADE;
