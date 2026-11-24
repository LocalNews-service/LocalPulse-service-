# LocalPulse — backend w Go i frontend Vue

Portal LocalPulse: brama API, cztery usługi domenowe i aplikacja frontendowa, uruchamiane lokalnie lub w Dockerze.

## Architektura

| Usługa | Odpowiedzialność | Port w sieci Compose |
| --- | --- | --- |
| `gateway` | routing, weryfikacja sesji, CORS | `8080` (publiczny) |
| `auth-service` | rejestracja, logowanie, sesje | wewnętrzny `8080` |
| `content-service` | artykuły, kategorie, miejscowości, portal, chatbot | wewnętrzny `8080` |
| `moderation-service` | zgłoszenia, ogłoszenia, wizytówki, powiadomienia, publikacja | wewnętrzny `8080` |
| `marketplace-service` | ogłoszenia lokalne, wiadomości, opinie, zgłoszenia naruszeń | wewnętrzny `8080` |
| `frontend` | aplikacja Vue budowana przez Vite, serwowana przez Nginx | `3000` (publiczny) |

Frontend w obrazie to statyczny build (`npm run build`) serwowany przez Nginx.
Nginx proxuje `/api/*` do bramy (`http://gateway:8080/`), więc przeglądarka
rozmawia wyłącznie z jednym adresem: `http://localhost:3000/api`.

Każda usługa to osobny binariusz w `cmd/<nazwa>`; wspólny kod żyje w `internal/`.

## Wymagania

- Go 1.23 lub nowszy
- Docker z Compose (opcjonalnie, do uruchomienia całości)

## Uruchomienie w Dockerze

```sh
cp .env.example .env
docker compose up -d --build
curl http://localhost:8080/health          # brama
curl http://localhost:3000/api/health      # to samo przez Nginx
open http://localhost:3000                 # aplikacja
```

Migracje SQL z `db/migrations` są aplikowane automatycznie przy starcie każdej usługi
(zmienna `MIGRATIONS_DIR`).

## Uruchomienie lokalne

```sh
export DATABASE_URL="postgres://localpulse:localpulse@localhost:5432/localpulse?sslmode=disable"
make build
./bin/auth-service &
./bin/content-service &
./bin/moderation-service &
./bin/marketplace-service &
./bin/gateway
```

## Endpointy

Publiczne przez bramę: `/auth/*`, `/categories`, `/localities`, `/posts`, `/incidents`,
`/portal/*`, `/pages/*`, `/chatbot`, `/marketplace/*`, `/classifieds`, `/businesses`.

Aliasy giełdy lokalnej: `/ads` → `/marketplace/ads`, `/favorites` → `/marketplace/favorites`,
`/messages` → `/marketplace/messages`.

Wymagają sesji: `/submissions/*`, `/notifications/*`, `/ads/*` (zapis), `/favorites`, `/messages`,
`/editor/*` (dodatkowo rola redaktora).

### Sesja w ciasteczku

`POST /auth/login` i `POST /auth/register` ustawiają ciasteczko `lp_session`
(HttpOnly, SameSite=Lax, TTL z `SESSION_TTL`), a `POST /auth/logout` je czyści.
Brama akceptuje sesję zarówno z ciasteczka, jak i z nagłówka `Authorization: Bearer`,
a do usług wewnętrznych przekazuje tożsamość w `X-User-Id` i `X-User-Role`.
`GET /auth/session` zwraca dane zalogowanego użytkownika na podstawie ciasteczka.

## Zmienne środowiskowe

| Zmienna | Domyślnie | Opis |
| --- | --- | --- |
| `HTTP_ADDR` | `:8080` | adres nasłuchu usługi |
| `DATABASE_URL` | — | DSN PostgreSQL |
| `MIGRATIONS_DIR` | — | katalog z migracjami (gdy ustawiony, migracje są aplikowane) |
| `SESSION_TTL` | `168h` | czas życia sesji |
| `SESSION_COOKIE_SECURE` | `false` | flaga `Secure` dla ciasteczka sesji (włącz na HTTPS) |
| `ALLOWED_ORIGINS` | `http://localhost:5173,http://127.0.0.1:5173` | dozwolone originy CORS |
| `RECAPTCHA_SECRET_KEY` | pusty | brak klucza wyłącza weryfikację reCAPTCHA |
| `RECAPTCHA_MIN_SCORE` | `0.5` | minimalny wynik reCAPTCHA v3 |
| `AUTH_SERVICE_URL` | `http://127.0.0.1:8081` | adres usługi auth dla bramy |
| `CONTENT_SERVICE_URL` | `http://127.0.0.1:8082` | adres usługi treści dla bramy |
| `MODERATION_SERVICE_URL` | `http://127.0.0.1:8083` | adres usługi moderacji dla bramy |
| `MARKETPLACE_SERVICE_URL` | `http://127.0.0.1:8084` | adres usługi marketplace dla bramy |

## Struktura

```
cmd/                     punkty wejścia usług
internal/app             start serwera, graceful shutdown, health
internal/auth            role, sesje, hashowanie haseł
internal/authsvc         logika uwierzytelniania, handlery, middleware
internal/chatbotsvc      asystent czatu
internal/config          konfiguracja ze zmiennych środowiskowych
internal/contentsvc      handlery treści i portalu
internal/db              pula połączeń i migracje
internal/httpx           router, odpowiedzi JSON, middleware, klient HTTP
internal/marketplacerepo zapytania marketplace
internal/marketplacesvc  handlery marketplace
internal/modclient       klient usługi moderacji
internal/modsvc          handlery moderacji
internal/model           modele domenowe i kontrakty JSON
internal/repo            repozytoria PostgreSQL
internal/validate        walidacja danych wejściowych
db/migrations            schemat bazy
```
