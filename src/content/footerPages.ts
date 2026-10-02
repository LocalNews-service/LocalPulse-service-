export interface FooterPageSection {
  heading?: string;
  paragraphs: string[];
  list?: string[];
}

export interface FooterPageContent {
  title: string;
  description: string;
  sections: FooterPageSection[];
}

export const INFO_PAGES: Record<string, FooterPageContent> = {
  "o-nas": {
    title: "O nas",
    description:
      "Biłgorajska — lokalny serwis informacyjny o zdarzeniach, wiadomościach i życiu społeczności w regionie.",
    sections: [
      {
        paragraphs: [
          "Biłgorajska.pl to platforma łącząca mieszkańców powiatu biłgorajskiego z aktualnymi informacjami: wypadkami drogowymi, pożarami, komunikatami służb, pogodą i wydarzeniami lokalnymi.",
          "Współpracujemy z mieszkańcami, którzy zgłaszają zdarzenia przez panel użytkownika, oraz z redakcją weryfikującą materiały przed publikacją.",
        ],
      },
      {
        heading: "Nasza misja",
        paragraphs: [
          "Szybka, rzetelna i zrozumiała informacja o tym, co dzieje się w Twojej okolicy — bez sensacji, z naciskiem na bezpieczeństwo i fakty.",
        ],
      },
    ],
  },
  redakcja: {
    title: "Redakcja",
    description: "Zespół redakcyjny Biłgorajskiej — kontakt i zasady publikacji.",
    sections: [
      {
        paragraphs: [
          "Materiały publikowane na portalu przechodzą weryfikację redakcyjną. Zgłoszenia użytkowników są sprawdzane pod kątem miejsca zdarzenia, czasu i wiarygodności opisu.",
        ],
      },
      {
        heading: "Godziny pracy redakcji",
        list: [
          "Poniedziałek–piątek: 8:00–18:00",
          "Sobota: 9:00–14:00",
          "Dyżur alarmowy: całodobowo (telefon poniżej)",
        ],
        paragraphs: [],
      },
      {
        heading: "Kontakt z redakcją",
        paragraphs: [
          "E-mail: redakcja@112bilgoraj.pl",
          "Telefon alarmowy redakcji: 533 188 100",
        ],
      },
    ],
  },
  reklama: {
    title: "Reklama",
    description: "Możliwości promocji firm i wydarzeń na Biłgorajskiej.",
    sections: [
      {
        paragraphs: [
          "Oferujemy banery na stronie głównej, sekcjach lokalnych, newsletterze oraz w katalogu firm. Dostępne są pakiety miesięczne i kampanie sezonowe (np. dni miasta, święta).",
        ],
      },
      {
        heading: "Formaty",
        list: [
          "Baner górny (ticker / hero)",
          "Widget w kolumnie bocznej",
          "Wyróżnienie w katalogu firm",
          "Sponsorowana pigułka w artykule",
        ],
        paragraphs: [],
      },
      {
        heading: "Zapytania handlowe",
        paragraphs: [
          "Napisz na reklama@112bilgoraj.pl z krótkim opisem branży i budżetu — przygotujemy ofertę w ciągu 2 dni roboczych.",
        ],
      },
    ],
  },
  kontakt: {
    title: "Kontakt",
    description: "Skontaktuj się z redakcją Biłgorajskiej.",
    sections: [
      {
        heading: "Telefon alarmowy redakcji",
        paragraphs: ["533 188 100 — dyżur informacyjny, zgłoszenia pilne."],
      },
      {
        heading: "E-mail",
        paragraphs: [
          "Redakcja: redakcja@112bilgoraj.pl",
          "Reklama: reklama@112bilgoraj.pl",
          "Ogłoszenia: ogloszenia@112bilgoraj.pl",
          "Katalog firm: firmy@112bilgoraj.pl",
        ],
      },
      {
        heading: "Adres",
        paragraphs: [
          "Biłgorajska.pl — Redakcja",
          "ul. Tysiąclecia 25",
          "23-400 Biłgoraj",
        ],
      },
    ],
  },
  "polityka-prywatnosci": {
    title: "Polityka prywatności",
    description: "Zasady przetwarzania danych osobowych i plików cookie.",
    sections: [
      {
        paragraphs: [
          "Administratorem danych jest operator serwisu Biłgorajska.pl. Przetwarzamy dane podane przy rejestracji (imię, e-mail) oraz techniczne logi serwera w celu zapewnienia bezpieczeństwa.",
        ],
      },
      {
        heading: "Podstawy prawne",
        list: [
          "Wykonanie umowy (konto użytkownika)",
          "Uzasadniony interes (statystyki, bezpieczeństwo)",
          "Zgoda (newsletter, powiadomienia push, marketing)",
        ],
        paragraphs: [],
      },
      {
        heading: "Pliki cookie",
        paragraphs: [
          "Korzystamy z plików cookie niezbędnych, analitycznych i reklamowych. Ustawieniami zarządza baner zgód (Google CMP, zgodność z TCF IAB, ID platformy: 300).",
          "Możesz w każdej chwili zmienić zgodę przez link „Prywatność i cookies” w stopce strony.",
        ],
      },
      {
        heading: "Twoje prawa",
        paragraphs: [
          "Przysługuje Ci dostęp do danych, sprostowanie, usunięcie, ograniczenie przetwarzania, przenoszenie danych oraz sprzeciw. Kontakt: redakcja@112bilgoraj.pl.",
        ],
      },
    ],
  },
  regulamin: {
    title: "Regulamin",
    description: "Warunki korzystania z serwisu Biłgorajska.pl.",
    sections: [
      {
        paragraphs: [
          "Korzystając z portalu, akceptujesz niniejszy regulamin. Konto użytkownika służy do zgłaszania zdarzeń lokalnych; publikacja artykułów następuje po weryfikacji redakcji.",
        ],
      },
      {
        heading: "Zakazane treści",
        list: [
          "Nieprawdziwe lub wprowadzające w błąd informacje",
          "Treści naruszające prawo lub dobra osobiste",
          "Mowa nienawiści, treści pornograficzne lub promujące przemoc",
          "Spam i reklama bez zgody redakcji",
        ],
        paragraphs: [],
      },
      {
        heading: "Odpowiedzialność",
        paragraphs: [
          "Użytkownik ponosi odpowiedzialność za treść zgłoszenia. Redakcja zastrzega prawo do odrzucenia, edycji lub usunięcia materiału bez podania przyczyny.",
        ],
      },
    ],
  },
};

export const CLASSIFIEDS_CONTENT: Record<string, FooterPageContent> = {
  index: {
    title: "Ogłoszenia",
    description: "Lokalne ogłoszenia mieszkańców — sprzedaż, usługi, praca, wynajem.",
    sections: [
      {
        paragraphs: [
          "Sekcja ogłoszeń umożliwia dodawanie bezpłatnych ogłoszenia lokalnych z możliwością wyróżnienia płatnego. Ogłoszenia są moderowane przed publikacją.",
        ],
      },
      {
        heading: "Kategorie",
        list: [
          "Motoryzacja i maszyny",
          "Nieruchomości",
          "Praca",
          "Usługi i rzemiosło",
          "Dom i ogród",
          "Pozostałe",
        ],
        paragraphs: [],
      },
    ],
  },
  dodaj: {
    title: "Dodaj ogłoszenie",
    description: "Opublikuj ogłoszenie na Biłgorajskiej.",
    sections: [
      {
        paragraphs: [
          "Aby dodać ogłoszenie, załóż konto użytkownika i wypełnij formularz z tytułem, opisem, kategorią oraz danymi kontaktowymi (telefon lub e-mail).",
          "Publikacja następuje po akceptacji moderatora — zwykle w ciągu 24 godzin w dni robocze.",
        ],
      },
      {
        heading: "Zasady",
        list: [
          "Jeden przedmiot na ogłoszenie",
          "Aktualne zdjęcia bez znaków wodnych obcych serwisów",
          "Zakaz treści dyskryminujących i nielegalnych",
        ],
        paragraphs: [],
      },
    ],
  },
  przegladaj: {
    title: "Przeglądaj ogłoszenia",
    description: "Aktualne ogłoszenia z regionu biłgorajskiego.",
    sections: [
      {
        paragraphs: [
          "Poniżej znajdziesz przykładowe ogłoszenia — pełna lista będzie dostępna po uruchomieniu modułu w panelu redakcji.",
        ],
      },
    ],
  },
  wyroznione: {
    title: "Wyróżnione oferty",
    description: "Ogłoszenia promowane na stronie głównej i w sekcji lokalnej.",
    sections: [
      {
        paragraphs: [
          "Wyróżnienie zapewnia lepszą widoczność przez 7 lub 30 dni, badge „Promowane” oraz pozycję na górze listy w wybranej kategorii.",
          "Cennik od 29 zł / tydzień — szczegóły: reklama@112bilgoraj.pl.",
        ],
      },
    ],
  },
};

export const BUSINESS_CONTENT: Record<string, FooterPageContent> = {
  index: {
    title: "Katalog firm",
    description: "Firmy i usługi z powiatu biłgorajskiego.",
    sections: [
      {
        paragraphs: [
          "Katalog firm to baza lokalnych przedsiębiorców: gastronomia, budowlanka, medycyna, prawo, handel i usługi. Wpis podstawowy jest bezpłatny.",
        ],
      },
    ],
  },
  dodaj: {
    title: "Dodaj firmę",
    description: "Zarejestruj firmę w katalogu Biłgorajskiej.",
    sections: [
      {
        paragraphs: [
          "Wyślij zgłoszenie na firmy@112bilgoraj.pl z nazwą firmy, adresem, NIP (opcjonalnie), godzinami otwarcia, opisem usług i logo w formacie PNG.",
          "Weryfikacja trwa do 3 dni roboczych.",
        ],
      },
    ],
  },
  przegladaj: {
    title: "Przeglądaj katalog",
    description: "Firmy z naszego regionu.",
    sections: [
      {
        paragraphs: [
          "Przeglądaj firmy według branży i miejscowości. Pełna wyszukiwarka zostanie udostępniona w kolejnej aktualizacji serwisu.",
        ],
      },
    ],
  },
  promowane: {
    title: "Promowane firmy",
    description: "Wyróżnione profile firm w katalogu.",
    sections: [
      {
        paragraphs: [
          "Promowane firmy pojawiają się na stronie głównej, w stopce oraz na górze wyników wyszukiwania. Pakiet obejmuje galerię zdjęć i link do strony WWW.",
        ],
      },
    ],
  },
};

export const HIGHLIGHTS_PAGE: FooterPageContent = {
  title: "Nie przegap",
  description: "Wydarzenia i akcje specjalne w regionie.",
  sections: [
    {
      paragraphs: [
        "Co tydzień wybieramy najciekawsze wydarzenia: koncerty, festyny, kiermisze, turnieje i akcje charytatywne w powiecie biłgorajskim.",
      ],
    },
    {
      heading: "Nadchodzące wydarzenia",
      list: [
        "5 czerwca — Dni Miasta Biłgoraj, koncert na rynku",
        "12 czerwca — Bieg charytatywny „Biegnij po zdrowie”, Tarnogród",
        "20 czerwca — Kiermasz rękodzieła, Frampol",
      ],
      paragraphs: [],
    },
  ],
};

/** Przykładowe karty ogłoszeń / firm na podstronach listowych */
export const SAMPLE_CLASSIFIEDS = [
  { id: "1", title: "Sprzedam VW Golf — rocznik 2018", place: "Biłgoraj", price: "42 000 zł" },
  { id: "2", title: "Wynajmę mieszkanie 3 pokoje", place: "Tarnogród", price: "2 200 zł/mc" },
  { id: "3", title: "Szukam pracy — magazynier", place: "Biłgoraj", price: "—" },
];

export const SAMPLE_BUSINESSES = [
  { id: "1", name: "Auto-Service Kowalski", category: "Mechanika", place: "Biłgoraj" },
  { id: "2", name: "Restauracja Pod Lipami", category: "Gastronomia", place: "Frampol" },
  { id: "3", name: "Gabinet Stomatologiczny Smile", category: "Medycyna", place: "Tarnogród" },
];
