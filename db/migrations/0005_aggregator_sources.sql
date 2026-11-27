-- Agregator treści: źródła (RSS, API, agencje, redakcje, materiały własne),
-- deduplikacja, kolejka redakcyjna i dziennik cyklu co 5 minut.

-- CreateEnum
CREATE TYPE "SourceKind" AS ENUM ('RSS', 'API', 'AGENCY', 'PARTNER', 'OWN');
CREATE TYPE "SourceTrust" AS ENUM ('LICENSED', 'PARTNER', 'PUBLIC_RSS', 'OWN');
CREATE TYPE "AggregatedStatus" AS ENUM ('PENDING', 'APPROVED', 'REJECTED', 'DUPLICATE');

-- CreateTable
CREATE TABLE "NewsSource" (
    "id" TEXT NOT NULL,
    "slug" TEXT NOT NULL,
    "name" TEXT NOT NULL,
    "kind" "SourceKind" NOT NULL DEFAULT 'RSS',
    "trust" "SourceTrust" NOT NULL DEFAULT 'PUBLIC_RSS',
    "url" TEXT NOT NULL,
    "apiKey" TEXT,
    "homepage" TEXT,
    "defaultCategoryId" TEXT,
    "defaultLocalitySlug" TEXT,
    "isActive" BOOLEAN NOT NULL DEFAULT true,
    "allowFullText" BOOLEAN NOT NULL DEFAULT false,
    "maxPerCycle" INTEGER NOT NULL DEFAULT 10,
    "lastFetchedAt" TIMESTAMP(3),
    "lastStatus" TEXT NOT NULL DEFAULT '',
    "lastError" TEXT NOT NULL DEFAULT '',
    "fetchedCount" INTEGER NOT NULL DEFAULT 0,
    "publishedCount" INTEGER NOT NULL DEFAULT 0,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP(3) NOT NULL,

    CONSTRAINT "NewsSource_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "AggregatedItem" (
    "id" TEXT NOT NULL,
    "sourceId" TEXT NOT NULL,
    "externalId" TEXT NOT NULL,
    "url" TEXT NOT NULL,
    "title" TEXT NOT NULL,
    "summary" TEXT NOT NULL DEFAULT '',
    "content" TEXT NOT NULL DEFAULT '',
    "imageUrl" TEXT,
    "publishedAt" TIMESTAMP(3) NOT NULL,
    "fetchedAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "status" "AggregatedStatus" NOT NULL DEFAULT 'PENDING',
    "fingerprint" TEXT NOT NULL,
    "similarity" DOUBLE PRECISION NOT NULL DEFAULT 0,
    "categoryId" TEXT,
    "localitySlug" TEXT,
    "postId" TEXT,
    "duplicateOfId" TEXT,
    "reviewedBy" TEXT,
    "reviewedAt" TIMESTAMP(3),
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "AggregatedItem_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "AggregatorRun" (
    "id" TEXT NOT NULL,
    "startedAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "finishedAt" TIMESTAMP(3),
    "sources" INTEGER NOT NULL DEFAULT 0,
    "fetched" INTEGER NOT NULL DEFAULT 0,
    "stored" INTEGER NOT NULL DEFAULT 0,
    "duplicates" INTEGER NOT NULL DEFAULT 0,
    "autoPublished" INTEGER NOT NULL DEFAULT 0,
    "errors" INTEGER NOT NULL DEFAULT 0,
    "note" TEXT NOT NULL DEFAULT '',

    CONSTRAINT "AggregatorRun_pkey" PRIMARY KEY ("id")
);

-- CreateIndex
CREATE UNIQUE INDEX "NewsSource_slug_key" ON "NewsSource"("slug");
CREATE INDEX "NewsSource_active_idx" ON "NewsSource"("isActive");
CREATE UNIQUE INDEX "AggregatedItem_source_external_key" ON "AggregatedItem"("sourceId", "externalId");
CREATE INDEX "AggregatedItem_status_fetched_idx" ON "AggregatedItem"("status", "fetchedAt");
CREATE INDEX "AggregatedItem_fingerprint_idx" ON "AggregatedItem"("fingerprint");
CREATE INDEX "AggregatorRun_started_idx" ON "AggregatorRun"("startedAt");

-- AddForeignKey
ALTER TABLE "NewsSource" ADD CONSTRAINT "NewsSource_defaultCategoryId_fkey" FOREIGN KEY ("defaultCategoryId") REFERENCES "Category"("id") ON DELETE SET NULL ON UPDATE CASCADE;
ALTER TABLE "AggregatedItem" ADD CONSTRAINT "AggregatedItem_sourceId_fkey" FOREIGN KEY ("sourceId") REFERENCES "NewsSource"("id") ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "AggregatedItem" ADD CONSTRAINT "AggregatedItem_categoryId_fkey" FOREIGN KEY ("categoryId") REFERENCES "Category"("id") ON DELETE SET NULL ON UPDATE CASCADE;
ALTER TABLE "AggregatedItem" ADD CONSTRAINT "AggregatedItem_duplicateOfId_fkey" FOREIGN KEY ("duplicateOfId") REFERENCES "AggregatedItem"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- Seed: źródła publicznych kanałów RSS polskich portali informacyjnych.
INSERT INTO "NewsSource" (id, slug, name, kind, trust, url, homepage, "allowFullText", "maxPerCycle", "updatedAt")
VALUES
    (gen_random_uuid()::text, 'onet-wiadomosci', 'Onet Wiadomości', 'RSS', 'PUBLIC_RSS',
     'https://wiadomosci.onet.pl/.feed', 'https://wiadomosci.onet.pl', false, 10, now()),
    (gen_random_uuid()::text, 'wp-wiadomosci', 'Wirtualna Polska Wiadomości', 'RSS', 'PUBLIC_RSS',
     'https://wiadomosci.wp.pl/rss.xml', 'https://wiadomosci.wp.pl', false, 10, now()),
    (gen_random_uuid()::text, 'interia-wydarzenia', 'Interia Wydarzenia', 'RSS', 'PUBLIC_RSS',
     'https://wydarzenia.interia.pl/feed', 'https://wydarzenia.interia.pl', false, 10, now()),
    (gen_random_uuid()::text, 'tvn24-najnowsze', 'TVN24', 'RSS', 'PUBLIC_RSS',
     'https://tvn24.pl/najnowsze.xml', 'https://tvn24.pl', false, 10, now()),
    (gen_random_uuid()::text, 'rmf24-najnowsze', 'RMF FM', 'RSS', 'PUBLIC_RSS',
     'https://www.rmf24.pl/fakty/feed', 'https://www.rmf24.pl', false, 10, now())
ON CONFLICT ("slug") DO NOTHING;
