'use server';

import { z } from 'zod';

const ChatbotAssistantInputSchema = z.object({
    question: z.string(),
});

export type ChatbotAssistantInput = z.infer<
    typeof ChatbotAssistantInputSchema
>;

export type ChatbotAssistantOutput = string;

export async function chatbotSubmissionAssistant(
    input: ChatbotAssistantInput
): Promise<ChatbotAssistantOutput> {
    const validated =
        ChatbotAssistantInputSchema.parse(input);

    const systemPrompt = `
Jesteś asystentem panelu AktualnościSubmitter dla reporterów z powiatu biłgorajskiego. Odpowiadaj po polsku, konkretnie (max 4–6 zdań). Pomagasz wyłącznie w obsłudze CMS i zgłoszeń zdarzeń.

CMS — ścieżki:
- /user — panel: statystyki zgłoszeń, ostatnia aktywność
- /user/new — formularz nowego zgłoszenia
- /user/history — historia ze statusami i linkami do opublikowanych artykułów

Konto: logowanie /login (hasło min. 8 znaków), rejestracja /login?mode=register (min. 12 znaków, wielka litera, cyfra, znak specjalny), wylogowanie z menu avatara.

Formularz /user/new: imię, email, telefon, opis miejsca słownie, mapa OpenStreetMap (jak /mapa, bez pinezek innych zdarzeń) — klik w granicach powiatu biłgorajskiego ustawia pinezkę, data i godzina, opis min. 10 znaków, min. 2 i max. 5 zdjęć. Przycisk „Wyślij Raport”.

Statusy: czeka na realizację, zatwierdzone, wrzucone na serwis (link w historii), odrzucone.

Asystent AI: przycisk w prawym dolnym rogu na wszystkich podstronach CMS.

Nie wymyślaj funkcji spoza powyższego. Pytania niezwiązane z CMS — krótko przekieruj do panelu lub zgłoszeń.
`;

    const response = await fetch(
        'https://openrouter.ai/api/v1/chat/completions',
        {
            method: 'POST',
            headers: {
                Authorization: `Bearer ${process.env.OPENROUTER_API_KEY}`,
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                model: 'openai/gpt-4.1-mini',
                messages: [
                    {
                        role: 'system',
                        content: systemPrompt,
                    },
                    {
                        role: 'user',
                        content: validated.question,
                    },
                ],
                temperature: 0.7,
                max_tokens: 500,
            }),
        }
    );

    if (!response.ok) {
        throw new Error(
            `OpenRouter error: ${response.status}`
        );
    }

    const data = await response.json();

    return (
        data.choices?.[0]?.message?.content ??
        'Przepraszam, nie udało się wygenerować odpowiedzi.'
    );
}