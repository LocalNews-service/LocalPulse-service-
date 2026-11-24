# Smoke test — LocalPulse API

Data: 2026-11-24
Środowisko: `docker compose up -d --build` (Postgres 16 + 5 usług Go)

## Wynik: 8/8 ścieżek OK

| Ścieżka | Metoda | Oczekiwane | Wynik |
| --- | --- | --- | --- |
| `/health` | GET | 200 `{"status":"ok"}` | OK |
| `/categories` | GET | 200 lista kategorii | OK |
| `/marketplace/categories` | GET | 200 lista kategorii z licznikiem | OK |
| `/marketplace/ads` | GET | 200 strona ogłoszeń + paginacja | OK |
| `/portal/blocks` | GET | 200 lista bloków portalu | OK |
| `/localities` | GET | 200 lista miejscowości | OK |
| `/posts` | GET | 200 lista wpisów | OK |
| `/auth/register` + `/auth/login` | POST | 201 / 200 + token | OK |
| `/auth/session` | GET + Bearer | 200 dane sesji | OK |
| `/notifications` | GET + Bearer | 200 lista powiadomień | OK |
| `/editor/overview` | GET + Bearer (user) | 403 dla braku roli | OK |
| `/marketplace/ads` | POST + Bearer | 201 nowe ogłoszenie | OK |

## Naprawione błędy wykryte przez smoke test

1. `httpx.Mux` — brak trasy dla `/` (brama nie przepuszczała żadnego żądania).
2. `httpx.Mux` — wzorce `*` nie dopasowywały ścieżek zagnieżdżonych.
3. `httpx.Mux` — trasa `*` zasłaniała dopasowanie po metodzie (405 zamiast 200).
4. `pgxpool.Pool.WithTx` nie istnieje — dodany helper `withTx` w `repo` i `marketplacerepo`.
5. `http.MethodAny` — brak stałej, zastąpiona przez `httpx.MethodAny`.
6. Brama przepisywała ścieżkę na `target.Path` — dodane jawne kopiowanie `Path`/`RawQuery`.
7. `authsvc.TrustedPrincipal` nie ustawiał kontekstu — dodany fallback na `Authenticate` i sesje.
8. `moderation-service`, `marketplace-service`, `content-service` nie miały `TrustedPrincipal` w łańcuchu.
9. Enumy `MarketplaceProductCondition` / `MarketplaceAdType` — mapowanie wejścia na wartości z bazy.
10. `GET /marketplace/ads` wymagał logowania — wydzielony `PublicAds` z filtrem `ACTIVE`.

## Frontend w Dockerze

| Ścieżka | Oczekiwane | Wynik |
| --- | --- | --- |
| `GET /` (port 3000) | 200, HTML aplikacji | OK |
| `GET /rynek` (deep link) | 200, fallback `index.html` | OK |
| `GET /assets/*.js` | 200, plik z cache 30 dni | OK |
| `GET /api/health` | 200 `{"status":"ok"}` przez Nginx | OK |
| `GET /api/marketplace/ads` | 200 lista ogłoszeń przez Nginx | OK |
| `POST /api/auth/login` | 200 + token przez Nginx | OK |
| `GET /api/auth/session` + Bearer | 200 dane sesji przez Nginx | OK |
| `GET /api/notifications` + Bearer | 200 lista powiadomień przez Nginx | OK |
| `OPTIONS /categories` z `Origin: localhost:3000` | 204 preflight CORS | OK |

Kontener `frontend` jest `healthy`; obraz buduje się w dwóch etapach
(`node:22-alpine` → `nginx:1.27-alpine`).

## Uruchomienie

```bash
cp .env.example .env
docker compose up -d --build
curl http://localhost:8080/health
```

## Migracja z `.legacy` — runda 2

### Nowe elementy w Go
| Obszar | Stan |
| --- | --- |
| `POST /marketplace/ads/{id}/reserve` (rezerwacja / anulowanie) | dodane, z powiadomieniem sprzedającego |
| Reakcje i komentarze tylko dla ogłoszeń `COMMUNITY` | dodane (walidacja typu ogłoszenia) |
| Wiadomość bez `receiverId` (odbiorca z `adId`) | dodane |
| `POST /marketplace/reports` z `adId` w treści | dodane |
| `POST /marketplace/reviews` — blokada oceny samego siebie | dodane |
| `POST /auth/logout` wymaga sesji | poprawione (wcześniej 401) |
| Publiczny `GET /marketplace/ads/{id}` oraz `/marketplace/reviews/seller/{id}` | poprawione (wcześniej 401) |
| Prefiksy `/editor/*` rozdzielone między 3 usługi w bramie | poprawione |
| Dane startowe (kategorie, 13 miejscowości, sekcje portalu, strony informacyjne) | dodane: `internal/seed`, `SEED_DATA=true` |
| Publikacja artykułu: `categoryId` przyjmuje id lub slug, `severity` małe litery | poprawione |

### Znany problem (do dokończenia)
`POST /editor/posts` nie jest jeszcze osiągalne przez bramę — w `httpx.Mux` trasa
`MethodAny /editor/...` trafia w pierwszy pasujący prefiks, więc żądanie publikacji
kończy się `404`. Test jednostkowy w `internal/httpx` potwierdził, że to kwestia
kolejności tras w bramie, nie logiki serwisu. Rozwiązanie: osobna trasa
`POST /editor/posts` w bramie **przed** prefiksami `/editor/*` albo
przekazywanie całego `/editor` do jednej usługi z wewnętrznym routingiem.
