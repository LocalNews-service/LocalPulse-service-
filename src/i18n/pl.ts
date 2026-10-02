/**
 * Polish translations — single source of truth for all UI text.
 * NO emojis anywhere.
 */
const pl = {
  // App
  appName: "Biłgorajska",
  appTagline: "Lokalne zdarzenia w czasie rzeczywistym",

  branding: {
    logoPrefix: "Biłgo",
    logoSuffix: "rajska",
  },

  // Nav
  nav: {
    home: "Strona główna",
    sections: "Sekcje",
    map: "Mapa na żywo",
    report: "Zgłoś",
    admin: "Panel admina",
    mySubmissions: "Moje zgłoszenia",
    category: "Lokalnie",
  },

  portal: {
    pageTitle: "Sekcje i usługi",
    pageDescription:
      "Nawigacja, pogoda, kalendarz imprez, sonda i inne elementy portalu w jednym miejscu.",
    navTitle: "Menu portalu",
    centerTitle: "Usługi lokalne",
    centerBody:
      "Tutaj znajdziesz wszystkie sekcje boczne portalu: kategorie, pogodę, najczęściej czytane artykuły, kalendarz wydarzeń oraz ankiety. Treści można edytować w panelu redaktora.",
    weather: "Pogoda",
    events: "Kalendarz imprez",
    poll: "Sonda",
  },

  cookie: {
    bannerTitle: "Ustawienia dotyczące prywatności i plików cookie",
    bannerBody:
      "Używamy plików cookie i podobnych technologii, aby poprawić działanie serwisu, analizować ruch i personalizować treści. Możesz zarządzać zgodami w dowolnym momencie.",
    tcfNotice:
      "Zarządzana przez Google. Zgodność z zasadami TCF organizacji IAB. ID platformy: 300",
    accept: "Akceptuję",
    manage: "Ustawienia",
    settingsLabel: "Ustawienia prywatności i plików cookie",
    settingsShort: "Prywatność i cookies",
  },

  // Auth
  auth: {
    signIn: "Zaloguj się",
    signOut: "Wyloguj się",
    login: "Logowanie",
    register: "Rejestracja",
    userLogin: "Logowanie użytkownika",
    userRegister: "Rejestracja użytkownika",
    editorLogin: "Logowanie redaktora",
    checkingAuth: "Sprawdzanie uprawnień…",
    accessDenied: "Brak dostępu",
    accessDeniedDesc:
      "Nie masz uprawnień administratora. Skontaktuj się z administratorem.",
    backToHome: "Powrót na stronę główną",
    loginRequired: "Wymagane logowanie",
  },

  // Header
  header: {
    liveLabel: "NA ŻYWO",
    breakingTicker:
      "Karambol na autostradzie A1 — Pożar w centrum — Ostrzeżenie przed burzą",
    menu: "Menu",
  },

  // Hero
  hero: {
    breaking: "PILNE",
    live: "NA ŻYWO",
  },

  // Index
  index: {
    latestIncidents: "Najnowsze zdarzenia",
    metaDescription:
      "Biłgorajska — lokalne zdarzenia, wypadki i wiadomości z regionu w czasie rzeczywistym.",
  },

  // Categories (no emojis)
  categories: {
    all: "Wszystkie",
    accident: "Wypadki",
    fire: "Pożary",
    police: "Policja",
    emergency: "Ratunkowe",
    weather: "Pogoda",
    crime: "Przestępstwa",
  },

  // Severity
  severity: {
    critical: "Krytyczny",
    high: "Wysoki",
    medium: "Średni",
    low: "Niski",
  },

  // Article page
  article: {
    notFound: "Artykuł nie znaleziony",
    backToHome: "Powrót na stronę główną",
    back: "Wstecz",
    quickFacts: "Kluczowe informacje",
    location: "Lokalizacja",
    severity: "Powaga",
    timeline: "Chronologia zdarzenia",
    share: "Udostępnij",
    reportSimilar: "Zgłoś podobne zdarzenie",
    views: "wyświetlenia",
    comments: "komentarze",
  },

  // Live feed
  liveFeed: {
    title: "Relacja na żywo",
  },

  // Trending
  trending: {
    title: "Popularne teraz",
    views: "wyświetleń",
  },

  // Map
  map: {
    title: "Mapa zdarzeń na żywo",
    active: "Aktywne",
    clickMarkers: "Mapa interaktywna — kliknij znaczniki, aby zobaczyć zdarzenia",
    fullArticle: "Pełny artykuł",
    close: "Zamknij",
  },

  // Submit
  submit: {
    title: "Zgłoś zdarzenie",
    subtitle:
      "Pomóż informować społeczność. Wszystkie zgłoszenia są weryfikowane przed publikacją.",
    submittingAs: "Zgłaszasz jako",
    anonymous: "Anonimowo",
    incidentTitle: "Tytuł zdarzenia",
    incidentTitlePlaceholder: "Krótki opis tego, co się wydarzyło",
    category: "Kategoria",
    categoryPlaceholder: "Wybierz kategorię",
    locationLabel: "Lokalizacja",
    locationPlaceholder: "Ulica, skrzyżowanie lub rejon",
    description: "Opis",
    descriptionPlaceholder:
      "Co się wydarzyło? Podaj szczegóły: czas, poszkodowani, zamknięcia dróg…",
    media: "Zdjęcia / filmy",
    mediaTap: "Kliknij, aby dodać, lub przeciągnij pliki",
    mediaFormats: "JPG, PNG, MP4 do 50 MB",
    anonymousToggle: "Zgłoś anonimowo",
    anonymousDesc: "Twoja tożsamość nie będzie ujawniona",
    submitButton: "Wyślij zgłoszenie",
    submitting: "Wysyłanie…",
    missingFields: "Brakujące pola",
    missingFieldsDesc: "Wypełnij wszystkie wymagane pola.",
    success: "Zgłoszenie wysłane",
    successDesc: "Twoje zgłoszenie zostało przesłane do weryfikacji. Dziękujemy!",
    failed: "Wysłanie nie powiodło się",
    failedDesc: "Spróbuj ponownie później.",
  },

  // My submissions
  mySubmissions: {
    title: "Moje zgłoszenia",
    subtitle: "Śledź status swoich zgłoszeń",
    noSubmissions: "Brak zgłoszeń",
    noSubmissionsDesc: "Nie masz jeszcze żadnych zgłoszeń.",
    status: {
      pending: "Oczekujące",
      approved: "Zatwierdzone",
      rejected: "Odrzucone",
    },
  },

  // User / Editor CMS
  cms: {
    panelLabel: "Panel użytkownika",
    editorPanelLabel: "Panel redaktora",
    welcomeBack: "Witaj ponownie!",
    dashboardTitle: "Twoje centrum newsów",
    dashboardSubtitle: "Monitoruj postęp swoich zgłoszeń.",
    newSubmission: "Nowe zgłoszenie",
    historyTitle: "Historia zgłoszeń",
    historySubtitle: "Pełny rejestr Twojej aktywności reporterskiej.",
    reportNewEvent: "Zgłoś nowe wydarzenie",
    reportNewEventLead: "Twoja czujność pomaga budować naszą społeczność.",
    navDashboard: "Panel główny",
    navNew: "Nowe zgłoszenie",
    navHistory: "Historia",
    navSupport: "Wsparcie AI",
    loggedAs: "Zalogowany jako",
    logout: "Wyloguj",
    myPanel: "Mój panel",
    editorPanel: "Panel redaktora",
    settings: "Ustawienia",
    guestUser: "Użytkownik",
    stats: {
      all: "Wszystkie",
      published: "Opublikowane",
      inProgress: "W realizacji",
      rejected: "Odrzucone",
    },
  },

  // Admin
  admin: {
    title: "Panel administracyjny",
    metaDescription: "Panel administracyjny Biłgorajskiej",
    loggedAs: "Zalogowano jako",
    newArticle: "Nowy artykuł",
    articlesTab: "Artykuły",
    submissionsTab: "Zgłoszenia",
    noSubmissions: "Brak oczekujących zgłoszeń",
    approve: "Zatwierdź",
    reject: "Odrzuć",
    approved: "Zgłoszenie zatwierdzone",
    approvedDesc: "Raport został opublikowany.",
    rejected: "Zgłoszenie odrzucone",
    deleted: "Artykuł usunięty",
    errorApprove: "Nie udało się zatwierdzić zgłoszenia.",
    errorReject: "Nie udało się odrzucić zgłoszenia.",
    published: "opublikowany",
    preview: "Podgląd",
    edit: "Edytuj",
    delete: "Usuń",
    error: "Błąd",
    feedbackPlaceholder: "Opcjonalna informacja zwrotna…",
  },

  // Search
  search: {
    title: "Szukaj",
    placeholder: "Szukaj artykułów…",
    noResults: "Brak wyników",
    noResultsDesc: "Spróbuj innych słów kluczowych.",
    searching: "Wyszukiwanie…",
  },

  // Share
  share: {
    title: "Udostępnij",
    copyLink: "Kopiuj link",
    copied: "Skopiowano!",
    facebook: "Facebook",
    twitter: "X (Twitter)",
    linkedin: "LinkedIn",
    whatsapp: "WhatsApp",
  },

  footer: {
    tagline:
      "Lokalne wiadomości, zdarzenia i społeczność — Biłgoraj i powiat biłgorajski.",
    callUs: "Powiadom nas",
    emergencyPhone: "Telefon alarmowy redakcji",
    writeUs: "Napisz do nas",
    classifieds: "Ogłoszenia",
    classifiedsLinks: [
      { to: "/ads", label: "Strona ogłoszeń" },
      { to: "/ads/new", label: "Dodaj ogłoszenie" },
      { to: "/ads?type=SELL", label: "Sprzedam" },
      { to: "/ads?type=BUY", label: "Kupię" },
      { to: "/ads?type=COMMUNITY", label: "Społeczność" },
    ],
    business: "Katalog firm",
    businessLinks: [
      { to: "/katalog-firm", label: "Strona katalogu" },
      { to: "/katalog-firm/dodaj", label: "Dodaj firmę" },
      { to: "/katalog-firm/przegladaj", label: "Przeglądaj katalog" },
      { to: "/katalog-firm/promowane", label: "Promowane firmy" },
    ],
    highlights: "Nie przegap",
    highlightsDesc: "Wydarzenia i akcje w regionie.",
    seeEvents: "Zobacz kalendarz wydarzeń",
    about: "O nas",
    editorial: "Redakcja",
    advertising: "Reklama",
    contact: "Kontakt",
    privacy: "Polityka prywatności",
    terms: "Regulamin",
    copyright: "Biłgorajska.pl — Wszystkie prawa zastrzeżone",
  },

  // 404
  notFound: {
    title: "404",
    heading: "Strona nie istnieje",
    message:
      "nie został znaleziony. Strona mogła zostać usunięta, przeniesiona lub podany adres jest nieprawidłowy.",
    backHome: "Strona główna",
    goBack: "Wróć",
  },

  // Time
  time: {
    secondsAgo: (n: number) => `${n} s temu`,
    minutesAgo: (n: number) => `${n} min temu`,
    hoursAgo: (n: number) => `${n} godz. temu`,
    daysAgo: (n: number) => `${n} d temu`,
  },
} as const;

export default pl;
