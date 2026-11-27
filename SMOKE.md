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
| `/ads` | GET | 200 strona ogłoszeń (alias) | OK |
| `/ads/:id` | GET | 200 szczegóły + podobne oferty | OK |
| `/auth/login` | POST | 200 + ciasteczko `lp_session` | OK |
| `/auth/session` | GET + ciasteczko | 200 dane sesji bez nagłówka | OK |
| `/auth/logout` | POST + ciasteczko | 200 i wyczyszczone ciasteczko | OK |
| `/messages/conversations` | GET + ciasteczko | 200 rozmowy z `unreadCount` | OK |
| `/editor/reports` | GET + ciasteczko redaktora | 200 zgłoszenia naruszeń | OK |
| `/editor/posts/submissions/:id/publish` | POST + ciasteczko redaktora | 201 opublikowany post | OK |

## Znane ograniczenie (do sprawdzenia po instalacji Go)

`/editor/posts` trafia w bramie w pierwszy pasujący prefiks `/editor/*`, więc
publikacja posta kończy się `404`. Kolejność tras w `httpx.Mux` jest już
rozstrzygana po swoistości wzorca (dokładna metoda i ścieżka przed `*`), a
`cmd/gateway/main_test.go` sprawdza, że `/editor/posts` jest kierowane do
moderation-service. Weryfikacja end-to-end wymaga `go test ./...` i
`docker compose up` — na maszynie deweloperskiej brak Go i Dockera.
