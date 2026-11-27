import type { Severity } from "@/types";
import pl from "@/i18n/pl";

export interface SampleIncident {
  id: string;
  slug: string;
  title: string;
  summary: string;
  content: string;
  category: string;
  severity: Severity;
  location: string;
  coordinates: { lat: number; lng: number };
  timestamp: Date;
  imageUrl: string;
  isBreaking: boolean;
  isLive: boolean;
  views: number;
  comments: number;
  timeline?: { time: string; description: string }[];
  author?: { name: string; initials: string };
}

const now = Date.now();
const minutesAgo = (minutes: number) => new Date(now - minutes * 60_000);

export const sampleCategories = [
  { id: "all", slug: "wszystkie", label: pl.categories.all },
  { id: "accident", slug: "wypadki", label: pl.categories.accident },
  { id: "fire", slug: "pozary", label: pl.categories.fire },
  { id: "police", slug: "policja", label: pl.categories.police },
  { id: "emergency", slug: "ratunkowe", label: pl.categories.emergency },
  { id: "weather", slug: "pogoda", label: pl.categories.weather },
  { id: "crime", slug: "przestepstwa", label: pl.categories.crime },
];

export const sampleIncidents: SampleIncident[] = [
  {
    id: "1",
    slug: "zderzenie-na-dk74-pod-frampolem-2-rannych",
    title: "PILNE: Zderzenie trzech pojazdów na DK74 pod Frampolem — 2 osoby ranne",
    summary:
      "Na drodze krajowej nr 74 w okolicach Frampola doszło do zderzenia dwóch aut osobowych i busa. Ruch odbywa się wahadłowo.",
    content:
      "Do poważnego zdarzenia drogowego doszło na DK74 w pobliżu Frampola. Według wstępnych ustaleń służb w zderzeniu uczestniczyły dwa samochody osobowe i bus. Dwie osoby zostały przetransportowane do szpitala w Biłgoraju z obrażeniami niezagrażającymi życiu. Na miejscu pracują policja, straż pożarna i zespół ratownictwa medycznego. Kierowcy muszą liczyć się z utrudnieniami i ruchem wahadłowym przez najbliższe godziny.",
    category: "accident",
    severity: "critical",
    location: "DK74, okolice Frampola",
    coordinates: { lat: 50.6758, lng: 22.6706 },
    timestamp: minutesAgo(9),
    imageUrl: "https://images.unsplash.com/photo-1590496793929-36417d3117de?w=800&q=80",
    isBreaking: true,
    isLive: true,
    views: 2864,
    comments: 41,
    timeline: [
      { time: "07:18", description: "Pierwsze zgłoszenie o wypadku na DK74" },
      { time: "07:22", description: "Na miejsce zadysponowano straż pożarną i ZRM" },
      { time: "07:29", description: "Policja wprowadziła ruch wahadłowy" },
      { time: "07:37", description: "Dwie osoby przewieziono do szpitala w Biłgoraju" },
      { time: "07:45", description: "Trwa usuwanie uszkodzonych pojazdów z jezdni" },
    ],
  },
  {
    id: "2",
    slug: "pozar-budynku-gospodarczego-w-tarnogrodzie",
    title: "Pożar budynku gospodarczego w Tarnogrodzie — strażacy opanowali ogień",
    summary:
      "Kilka zastępów straży pożarnej interweniowało przy pożarze budynku gospodarczego na terenie Tarnogrodu.",
    content:
      "W godzinach porannych strażacy zostali wezwani do pożaru budynku gospodarczego w Tarnogrodzie. Ogień objął część dachu oraz składowane wewnątrz materiały. Dzięki szybkiej akcji udało się nie dopuścić do przeniesienia pożaru na sąsiedni budynek mieszkalny. Nie ma informacji o osobach poszkodowanych. Obecnie trwa dogaszanie pogorzeliska i ustalanie przyczyn zdarzenia.",
    category: "fire",
    severity: "high",
    location: "Tarnogród, ul. Kościelna",
    coordinates: { lat: 50.3612, lng: 22.7427 },
    timestamp: minutesAgo(24),
    imageUrl: "https://images.unsplash.com/photo-1486551937199-baf066858de7?w=800&q=80",
    isBreaking: true,
    isLive: true,
    views: 1742,
    comments: 26,
    timeline: [
      { time: "06:41", description: "Wpłynęło zgłoszenie o pożarze budynku gospodarczego" },
      { time: "06:47", description: "Na miejscu pojawiły się pierwsze zastępy OSP i PSP" },
      { time: "06:58", description: "Pożar zlokalizowano, obroniono pobliski dom" },
      { time: "07:16", description: "Rozpoczęto dogaszanie i przeszukiwanie obiektu" },
    ],
  },
  {
    id: "3",
    slug: "policyjny-poscig-zakonczony-zatrzymaniem-w-bilgoraju",
    title: "Policyjny pościg zakończony zatrzymaniem w Biłgoraju",
    summary:
      "Kierowca nie zatrzymał się do kontroli i próbował uciekać ulicami Biłgoraja. Został zatrzymany po krótkim pościgu.",
    content:
      "Do policyjnego pościgu doszło w Biłgoraju po tym, jak kierowca osobowego audi nie zatrzymał się do kontroli drogowej. Mężczyzna próbował uciekać ulicami miasta, jednak został zatrzymany w rejonie ul. Krzeszowskiej. Jak informują funkcjonariusze, 31-latek był trzeźwy, ale nie posiadał uprawnień do kierowania pojazdami. Nikomu nic się nie stało. Policja prowadzi dalsze czynności w tej sprawie.",
    category: "police",
    severity: "high",
    location: "Biłgoraj, ul. Krzeszowska",
    coordinates: { lat: 50.5386, lng: 22.7201 },
    timestamp: minutesAgo(47),
    imageUrl: "https://images.unsplash.com/photo-1557862921-37829c790f19?w=800&q=80",
    isBreaking: false,
    isLive: false,
    views: 1296,
    comments: 19,
  },
  {
    id: "4",
    slug: "ostrzezenie-imgw-dla-powiatu-bilgorajskiego",
    title: "Ostrzeżenie IMGW dla powiatu biłgorajskiego — burze i silny wiatr",
    summary:
      "Synoptycy ostrzegają przed burzami, porywami wiatru do 85 km/h oraz lokalnymi opadami gradu na terenie całego powiatu.",
    content:
      "IMGW wydało ostrzeżenie meteorologiczne dla powiatu biłgorajskiego. Według prognoz w godzinach popołudniowych i wieczornych mogą wystąpić intensywne opady deszczu, wyładowania atmosferyczne oraz porywy wiatru sięgające 85 km/h. Lokalnie możliwy jest grad. Służby apelują o zabezpieczenie przedmiotów na posesjach, unikanie parkowania pod drzewami oraz śledzenie kolejnych komunikatów pogodowych.",
    category: "weather",
    severity: "high",
    location: "Powiat biłgorajski",
    coordinates: { lat: 50.541, lng: 22.725 },
    timestamp: minutesAgo(63),
    imageUrl: "https://images.unsplash.com/photo-1605727216801-e27ce1d0cc28?w=800&q=80",
    isBreaking: false,
    isLive: false,
    views: 3187,
    comments: 12,
  },
  {
    id: "5",
    slug: "zaginiony-pies-odnaleziony-w-tereszpolu",
    title: "Zaginiony pies odnalazł się po dwóch dniach w Tereszpolu",
    summary:
      "Mieszkańcy Tereszpola i okolic przez dwa dni szukali psa, który uciekł podczas burzy. Zwierzę odnalazło się całe i zdrowe.",
    content:
      "Dobra wiadomość z Tereszpola. Pies, który zaginął podczas burzy, odnalazł się po dwóch dniach poszukiwań. W akcję zaangażowali się mieszkańcy, strażacy OSP oraz okoliczne schronisko. Zwierzę było wycieńczone, ale nie odniosło obrażeń. Właściciele dziękują wszystkim, którzy pomagali w poszukiwaniach.",
    category: "emergency",
    severity: "low",
    location: "Tereszpol",
    coordinates: { lat: 50.5792, lng: 22.8717 },
    timestamp: minutesAgo(120),
    imageUrl: "https://images.unsplash.com/photo-1543466835-00a7907e9de1?w=800&q=80",
    isBreaking: false,
    isLive: false,
    views: 892,
    comments: 8,
  },
];

export function getSeverityColor(severity: string): string {
  switch (severity) {
    case "critical":
      return "bg-alert text-alert-foreground";
    case "high":
      return "bg-urgent text-urgent-foreground";
    case "medium":
      return "bg-yellow-500 text-foreground";
    case "low":
      return "bg-success text-success-foreground";
    default:
      return "bg-muted text-muted-foreground";
  }
}

export function getSeverityLabel(severity: string): string {
  switch (severity) {
    case "critical":
      return pl.severity.critical;
    case "high":
      return pl.severity.high;
    case "medium":
      return pl.severity.medium;
    case "low":
      return pl.severity.low;
    default:
      return severity;
  }
}

export function getCategoryLabel(category: string): string {
  return sampleCategories.find((entry) => entry.id === category)?.label ?? category;
}

export function formatTimeAgo(date: Date | string): string {
  const target = typeof date === "string" ? new Date(date) : date;
  const seconds = Math.max(1, Math.floor((Date.now() - target.getTime()) / 1000));

  if (seconds < 60) return pl.time.secondsAgo(seconds);

  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return pl.time.minutesAgo(minutes);

  const hours = Math.floor(minutes / 60);
  if (hours < 24) return pl.time.hoursAgo(hours);

  return pl.time.daysAgo(Math.floor(hours / 24));
}
