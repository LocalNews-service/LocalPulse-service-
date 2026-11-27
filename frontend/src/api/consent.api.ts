import { request } from "./client";

export interface CookiePurpose {
  key: string;
  label: string;
  description: string;
  required: boolean;
}

export const COOKIE_PURPOSES: CookiePurpose[] = [
  {
    key: "necessary",
    label: "Niezbędne",
    description: "Utrzymują logowanie, bezpieczeństwo i zapamiętanie Twoich ustawień. Nie da się ich wyłączyć.",
    required: true,
  },
  {
    key: "analytics",
    label: "Analityczne",
    description: "Anonimowe statystyki odwiedzin: które artykuły czytacie najczęściej.",
    required: false,
  },
  {
    key: "advertising",
    label: "Reklamowe",
    description: "Dopasowanie reklam do Twoich zainteresowań i pomiar ich skuteczności.",
    required: false,
  },
  {
    key: "personalization",
    label: "Personalizacja",
    description: "Podpowiedzi treści, lokalne wiadomości i zapamiętane filtry.",
    required: false,
  },
  {
    key: "measurement",
    label: "Pomiar",
    description: "Zliczanie odsłon i zdarzeń, bez identyfikowania osób.",
    required: false,
  },
];

export type ConsentPurposes = Record<string, boolean>;

export interface ConsentDecision {
  id: string;
  visitorId: string;
  purposes: ConsentPurposes;
  policyVersion: string;
  createdAt: string;
}

export interface ConsentHistory {
  data: ConsentDecision[];
  purposes: string[];
  policyVersion: string;
}

export function saveConsent(
  visitorId: string,
  purposes: ConsentPurposes,
  policyVersion: string,
): Promise<ConsentDecision> {
  return request<ConsentDecision>("/consent", {
    method: "POST",
    body: { visitorId, purposes, policyVersion },
  });
}

export function fetchConsentHistory(visitorId: string): Promise<ConsentHistory> {
  return request<ConsentHistory>("/consent/history", { query: { visitorId } });
}
