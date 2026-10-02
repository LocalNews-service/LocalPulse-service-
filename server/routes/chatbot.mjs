import { z } from "zod";

const ChatInputSchema = z.object({
  question: z.string().trim().min(1).max(2000),
});

const CMS_KNOWLEDGE = `
Panel użytkownika (CMS) — ścieżki:
- /user — panel główny: podsumowanie zgłoszeń, statystyki, ostatnia aktywność
- /user/new — nowe zgłoszenie wydarzenia (formularz)
- /user/history — pełna historia zgłoszeń ze statusami

Logowanie i konto:
- Rejestracja: /login?mode=register (hasło min. 12 znaków przy rejestracji, przy logowaniu min. 8)
- Logowanie: /login
- Wylogowanie: menu użytkownika (avatar) → Wyloguj

Formularz nowego zgłoszenia (/user/new):
- Pola: imię i nazwisko, email, telefon, opis miejsca słownie, mapa z pinezką (klik na mapę powiatu biłgorajskiego), data i godzina zdarzenia, opis (min. 10 znaków)
- Zdjęcia: minimum 2, maksimum 5 — wymagane do wysłania
- Po wysłaniu: status „czeka na realizację”; redakcja weryfikuje

Statusy zgłoszeń:
- czeka na realizację — oczekuje na redakcję
- zatwierdzone — zaakceptowane, w przygotowaniu
- wrzucone na serwis — opublikowane (w historii link do artykułu)
- odrzucone — odrzucone z podaniem powodu

Mapa w formularzu:
- Ta sama mapa OpenStreetMap co /mapa, bez pinezek zdarzeń
- Kliknij miejsce zdarzenia w granicach powiatu biłgorajskiego
- Można uzupełnić opis miejsca na podstawie wskazania

Asystent AI:
- Przycisk w prawym dolnym rogu na wszystkich podstronach CMS
`;

function normalize(text) {
  return text.toLowerCase().normalize("NFD").replace(/\p{M}/gu, "");
}

function buildLocalResponse(question) {
  const q = normalize(question);

  if (/wylog|logout/.test(q)) {
    return "Aby się wylogować, kliknij avatar w prawym górnym rogu nagłówka CMS i wybierz „Wyloguj”. Zostaniesz przeniesiony na stronę logowania.";
  }

  if (/zalog|logow|hasl|hasło|password/.test(q)) {
    return "Logowanie: przejdź na /login. Rejestracja nowego konta: /login?mode=register. Hasło przy logowaniu musi mieć co najmniej 8 znaków; przy rejestracji — minimum 12 znaków z wielką literą, cyfrą i znakiem specjalnym.";
  }

  if (/historia|history|moje zgłosz|lista zgłosze/.test(q)) {
    return "Historię wszystkich zgłoszeń znajdziesz w menu bocznym pod „Historia” (/user/history). Zobaczysz datę, lokalizację i aktualny status każdego zgłoszenia.";
  }

  if (/nowe zgłosz|zgłoszenie|zgłosic|dodac|dodać|formularz|user\/new/.test(q)) {
    return "Nowe zgłoszenie tworzysz w „Nowe zgłoszenie” (/user/new). Uzupełnij dane kontaktowe, opisz miejsce, kliknij pinezkę na mapie (powiat biłgorajski), podaj datę i godzinę, opis zdarzenia (min. 10 znaków) oraz dodaj co najmniej 2 zdjęcia. Na końcu kliknij „Wyślij Raport”.";
  }

  if (/zdjec|zdjęc|foto|photo|obraz/.test(q)) {
    return "W formularzu zgłoszenia wymagane są minimum 2 zdjęcia (maksymalnie 5). Bez nich system nie pozwoli wysłać raportu. Zdjęcia pomagają redakcji zweryfikować zgłoszenie.";
  }

  if (/mapa|pinezk|pin|lokalizac|współrzędn|gps|miejsce na mapie/.test(q)) {
    return "W formularzu pod opisem miejsca jest mapa (jak na /mapa, bez zdarzeń innych użytkowników). Kliknij punkt, w którym wydarzyło się zdarzenie — pojawi się pinezka. Możesz też wpisać opis słowny w polu „Miejsce”. Zaznaczenie musi być w granicach powiatu biłgorajskiego.";
  }

  if (/status|odrzucon|publik|opublik|zatwierdz|realizac/.test(q)) {
    return "Statusy zgłoszeń: „czeka na realizację” (po wysłaniu), „zatwierdzone”, „wrzucone na serwis” (opublikowane — link w historii), „odrzucone”. Status zmienia redakcja — Ty widzisz aktualny stan w panelu i historii.";
  }

  if (/panel|kokpit|dashboard|\/user[^/]|strona główna cms/.test(q)) {
    return "Panel główny (/user) pokazuje statystyki zgłoszeń (wszystkie, opublikowane, w realizacji, odrzucone) oraz ostatnią aktywność. Stamtąd możesz przejść do nowego zgłoszenia lub historii.";
  }

  if (/redakcj|czas weryfik|ile czeka|kiedy/.test(q)) {
    return "Po wysłaniu zgłoszenia trafia ono do redakcji ze statusem „czeka na realizację”. Weryfikacja zwykle trwa około 15 minut w godzinach pracy redakcji. O publikacji lub odrzuceniu informuje status w panelu i historii.";
  }

  if (/opis zdarzen|co wpisa|pole opis/.test(q)) {
    return "W polu „Opis zdarzenia” opisz konkretnie: co się stało, gdzie dokładnie, czy są utrudnienia, dla kogo to istotne. Minimum 10 znaków. Im więcej konkretów, tym szybsza weryfikacja.";
  }

  if (/pomoc|jak|co to|cms|asystent/.test(q)) {
    return "Jestem asystentem AktualnościSubmitter. Mogę pomóc w: tworzeniu zgłoszeń (/user/new), mapie i pinezce, zdjęciach (min. 2), statusach zgłoszeń, historii (/user/history) i logowaniu. O co dokładnie chodzi?";
  }

  return "Nie jestem pewien pytania. Mogę pomóc przy: nowym zgłoszeniu (/user/new), mapie i pinezce, zdjęciach (min. 2), statusach zgłoszeń, historii (/user/history) lub logowaniu. Sprecyzuj proszę, co chcesz zrobić w panelu.";
}

async function callOpenRouter(question) {
  const apiKey = process.env.OPENROUTER_API_KEY;
  if (!apiKey) {
    return null;
  }

  const response = await fetch("https://openrouter.ai/api/v1/chat/completions", {
    method: "POST",
    headers: {
      Authorization: `Bearer ${apiKey}`,
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      model: process.env.OPENROUTER_MODEL ?? "openai/gpt-4.1-mini",
      messages: [
        {
          role: "system",
          content: `Jesteś asystentem panelu AktualnościSubmitter dla reporterów z powiatu biłgorajskiego. Odpowiadaj po polsku, konkretnie i zwięźle (max 4–6 zdań). Używaj wyłącznie wiedzy o CMS: nawigacja /user, /user/new, /user/history, formularz zgłoszenia, mapa+pinezka, min. 2 zdjęcia, statusy zgłoszeń, logowanie. Nie wymyślaj funkcji, których nie ma.${CMS_KNOWLEDGE}`,
        },
        { role: "user", content: question },
      ],
      temperature: 0.4,
      max_tokens: 600,
    }),
  });

  if (!response.ok) {
    return null;
  }

  const data = await response.json();
  return data.choices?.[0]?.message?.content?.trim() ?? null;
}

export async function handleChatbot(req, res) {
  const parsed = ChatInputSchema.safeParse(req.body);
  if (!parsed.success) {
    return res.status(400).json({ error: "Nieprawidłowe pytanie", code: "VALIDATION_ERROR" });
  }

  const question = parsed.data.question;

  try {
    const aiAnswer = await callOpenRouter(question);
    if (aiAnswer) {
      return res.json({ answer: aiAnswer });
    }
  } catch {
    /* fallback */
  }

  return res.json({ answer: buildLocalResponse(question) });
}
