# Zmiany 13–17 — stan i co dalej

## 13. Kreator ogłoszenia (4 kroki + podgląd + autosave)

- `frontend/src/lib/ad-draft.ts` — szkic w `localStorage` (`pk-ad-draft`), wersjonowany, wygasa po 14 dniach,
  autosave z opóźnieniem 600 ms, `draftCompleteness()` liczy procent wypełnienia.
- `frontend/src/views/marketplace/AdWizardView.vue` — kroki: kategoria → szczegóły → cena i kontakt → podgląd,
  baner „wróciliśmy do Twojego szkicu”, podgląd na żywo, publikacja przez `POST /ads`, po sukcesie szkic znika.
- Trasa `/ads/new` wskazuje teraz kreator (`MarketplaceAdFormView.vue` zostaje dla edycji `/ads/:id/edit`).
- Testy: `frontend/src/lib/ad-draft.spec.ts` (5 przypadków).

## 14. Katalog firm

Backend:
- `internal/directory/hours.go` — godziny tygodnia, `IsOpen` z obsługą przejścia przez północ, polskie nazwy dni.
- `internal/repo/directory.go` — lista z filtrami (`q`, `category`, `city`), karta firmy z opiniami, oceny, kategorie,
  klastry miast (`/businesses/map`).
- `internal/directorysvc/handlers.go` — `GET /businesses`, `/businesses/categories`, `/businesses/map`,
  `/businesses/:slug`, `POST /businesses/:slug/reviews`.
- Migracja `0003`: `slug` (backfill z unikalnym sufiksem), `lat`, `lng`, `openingHours` w `BusinessListing`,
  tabela `BusinessReview`.
- Testy: `internal/directory/hours_test.go`, `internal/repo/directory_test.go`.

Frontend:
- `api/directory.api.ts`, `lib/directory.ts` (+ `directory.spec.ts`, 9 testów).
- `BusinessListView.vue` (`/katalog-firm/firmy`), `BusinessDetailView.vue` (`/firma/:slug`),
  `BusinessCard.vue` (zadzwoń / nawiguj), `DirectoryMap.vue` (klastry z licznikami).
- `LeafletMap.vue` dostał `count` w markerze — klastry rysowane jako kółka z liczbą.

## 15. RSS/Atom i sitemap z bazy

- `internal/repo/feed.go` — najnowsze artykuły, ogłoszenia i wpisy sitemapy (artykuły, ogłoszenia, firmy, autorzy, tematy).
- `internal/feedsvc/handlers.go` — `/rss/artykuly.xml`, `/atom/artykuly.xml`, `/rss/ogloszenia.xml`,
  `/sitemap.xml` (statyczne strony + wpisy z bazy), `/robots.txt` blokujący panele.
- Gateway kieruje te ścieżki do `content-service`; stopka linkuje oba kanały RSS.

## 16. Panel zgód (TCF)

- `internal/repo/consents.go` + `internal/consentsvc/handlers.go` — `POST /consent` (append-only, wersja polityki,
  hash adresu IP, user-agent) i `GET /consent/history`.
- `frontend/src/api/consent.api.ts` — pięć celów zgodnych z TCF (niezbędne, analityczne, reklamowe, personalizacja, pomiar).
- `CookieConsent.vue` — baner z „Tylko niezbędne / Ustawienia / Akceptuję” oraz panel z przełącznikami;
  wybór zapisywany lokalnie i wysyłany do API, skrót „Prywatność i cookies” w stopce i przyklejony przycisk.
- `httpx.ClientAddress` i `httpx.TrimHeader` — wspólne helpery dla zgód.

## 17. Newsletter

Patrz `NEWSLETTER.md` — pełny flow: zapis, podwójne potwierdzenie, wypis, Resend → SMTP → log,
formularz w stopce i strony `/newsletter/potwierdz` oraz `/newsletter/wypisz`.

## 12. Chipy filtrów i zapisane wyszukiwania (frontend)

- `marketplace.api.ts` — `fetchMarketplaceFacets`, `fetchSavedSearches`, `createSavedSearch`, `updateSavedSearch`, `deleteSavedSearch`.
- `MarketplaceAdsView.vue` — chipy miast i kategorii z licznikami, panel `SavedSearchesPanel.vue`
  (zapis aktualnych filtrów, przełącznik powiadomień, licznik nowych ofert, usuwanie).

## Weryfikacja

- `npx vue-tsc --noEmit` — bez błędów.
- `npx vitest run` — 63 testy, wszystkie przechodzą (12 plików).
- `npx vite build` — build przechodzi.
- **Go**: `go build` / `go test` nie zostały uruchomione — w tym środowisku nie ma toolchainu Go.
  Do uruchomienia u siebie: `go build ./...` oraz `go test ./...` (nowe testy: `internal/directory`,
  `internal/newsletter`, `internal/newslettersvc`, `internal/repo`).

## Zmienne środowiskowe (nowe)

`PUBLIC_SITE_URL`, `RESEND_API_KEY`, `NEWSLETTER_FROM_NAME`, `NEWSLETTER_FROM_EMAIL`,
`NEWSLETTER_CONFIRM_PATH`, `NEWSLETTER_UNSUBSCRIBE_PATH`, `NEWSLETTER_RATE_PER_HOUR`,
`SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD` — w `.env.example` i `docker-compose.yml`.
