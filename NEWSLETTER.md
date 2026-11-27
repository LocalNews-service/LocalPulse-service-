# Newsletter — cały flow (API + backend + frontend)

## Jak to działa

1. **Zapis** — `POST /api/newsletter/subscribe` z `{ email, name?, city?, topics?, consent, source }`.
   Backend waliduje adres i zgodę, liczy próby z ostatniej godziny (limit `NEWSLETTER_RATE_PER_HOUR`, domyślnie 5),
   zapisuje adres jako `PENDING` z dwoma tokenami (potwierdzenie + wypisanie) i wysyła e-mail z linkiem.
   Odpowiedź `202 { status: "PENDING" }` — nigdy nie zdradza, czy adres już był na liście.
2. **Podwójne potwierdzenie** — link `GET /newsletter/potwierdz?token=…`.
   Backend ustawia `CONFIRMED`, `confirmedAt`, wysyła powitalne z linkiem do wypisania.
   Przeglądarka dostaje stronę HTML, klient API (Accept: application/json) — `200 { status: "CONFIRMED" }`.
3. **Wypisanie** — `GET /newsletter/wypisz?token=…` ustawia `UNSUBSCRIBED`; token jest ważny wielokrotnie,
   więc drugi klik nie jest błędem.
4. **Ponowne wysłanie potwierdzenia** — ponowny `subscribe` na adres `PENDING` wydaje nowy token i wysyła e-mail;
   na adres `CONFIRMED` odpowiada `202 { status: "EXISTS" }`.
5. **Status dla zalogowanego** — `GET /newsletter/status?email=…` → `PENDING | CONFIRMED | UNSUBSCRIBED | ""`.
6. **Panel redakcji** — `GET /editor/newsletter` (statystyki + lista) i `DELETE /editor/newsletter/:id`.

## Transport wiadomości (`internal/newsletter`)

| Warunek | Nadawca |
|---------|---------|
| `RESEND_API_KEY` ustawiony | Resend (`POST https://api.resend.com/emails`) |
| `SMTP_HOST` ustawiony | SMTP: STARTTLS + AUTH PLAIN, multipart text/HTML |
| nic z powyższych | `logSender` — treść (z linkiem) ląduje w logu usługi, flow działa lokalnie |

Każda wysyłka trafia do `NewsletterDelivery` (status, provider, id wiadomości, błąd).

## Zmienne środowiskowe

`PUBLIC_SITE_URL`, `RESEND_API_KEY`, `NEWSLETTER_FROM_NAME`, `NEWSLETTER_FROM_EMAIL`,
`NEWSLETTER_CONFIRM_PATH` (domyślnie `/newsletter/potwierdz`), `NEWSLETTER_UNSUBSCRIBE_PATH` (`/newsletter/wypisz`),
`NEWSLETTER_RATE_PER_HOUR`, `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD` — wszystkie w `.env.example`
i w `docker-compose.yml` (usługa `content-service`).

## Frontend

- `components/public/NewsletterSignup.vue` — formularz w stopce (adres + checkbox zgody, stan „sprawdź skrzynkę”).
- `views/public/NewsletterConfirmView.vue` — strona `/newsletter/potwierdz` i `/newsletter/wypisz`.
- `api/newsletter.api.ts` — zapis, status, lista i usuwanie w panelu.

## Baza

Migracja `db/migrations/0003_directory_consent_newsletter.sql`: `NewsletterSubscriber`, `NewsletterDelivery`,
enum `NewsletterStatus`, unikalny indeks na `emailNormalized` i na tokenach.

## Testy

`internal/newsletter/newsletter_test.go` (treść potwierdzenia, escapowanie, wybór transportu),
`internal/newslettersvc/handlers_test.go` (walidacja adresu, normalizacja tematów, losowość tokenów),
`internal/repo/directory_test.go`. Nieuruchomione w tym środowisku — brak toolchainu Go.
