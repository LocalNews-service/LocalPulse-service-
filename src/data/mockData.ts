export interface Incident {
    id: string;
    slug: string;
    title: string;
    summary: string;
    content: string;
    category: "accident" | "fire" | "police" | "emergency" | "weather" | "crime";
    severity: "low" | "medium" | "high" | "critical";
    location: string;
    coordinates: { lat: number; lng: number };
    timestamp: Date;
    imageUrl: string;
    isBreaking: boolean;
    isLive: boolean;
    views: number;
    comments: number;
    timeline?: { time: string; description: string }[];
}

export const categories = [
    { id: "all", label: "Wszystkie" },
    { id: "accident", label: "Wypadki" },
    { id: "fire", label: "Pożary" },
    { id: "police", label: "Policja" },
    { id: "emergency", label: "Ratunkowe" },
    { id: "weather", label: "Pogoda" },
    { id: "crime", label: "Przestępstwa" },
];

const now = new Date();
const minutesAgo = (m: number) => new Date(now.getTime() - m * 60000);

export const incidents: Incident[] = [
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
        coordinates: { lat: 50.5410, lng: 22.7250 },
        timestamp: minutesAgo(63),
        imageUrl: "https://images.unsplash.com/photo-1605727216801-e27ce1d0cc28?w=800&q=80",
        isBreaking: false,
        isLive: false,
        views: 3187,
        comments: 54,
    },
    {
        id: "5",
        slug: "wlamanie-do-sklepu-w-jozefowie-policja-zabezpiecza-monitoring",
        title: "Włamanie do sklepu w Józefowie — policja zabezpiecza monitoring",
        summary:
            "Nieznany sprawca włamał się w nocy do sklepu spożywczego w Józefowie. Trwa analiza nagrań z monitoringu.",
        content:
            "Policjanci z Biłgoraja prowadzą czynności w sprawie nocnego włamania do jednego ze sklepów w Józefowie. Sprawca miał dostać się do środka od zaplecza i ukraść gotówkę oraz wyroby tytoniowe. Funkcjonariusze zabezpieczyli ślady i nagrania z monitoringu. Na obecnym etapie śledczy nie podają szczegółów dotyczących strat. Osoby, które mogą posiadać informacje w tej sprawie, proszone są o kontakt z policją.",
        category: "crime",
        severity: "medium",
        location: "Józefów, ul. Biłgorajska",
        coordinates: { lat: 50.4817, lng: 23.0558 },
        timestamp: minutesAgo(128),
        imageUrl: "https://images.unsplash.com/photo-1586985289071-02bba1a8e680?w=800&q=80",
        isBreaking: false,
        isLive: false,
        views: 986,
        comments: 14,
    },
    {
        id: "6",
        slug: "awaria-wodociagu-w-centrum-bilgoraja-utrudnienia",
        title: "Awaria wodociągu w centrum Biłgoraja — utrudnienia na ul. Kościuszki",
        summary:
            "Pęknięcie rury wodociągowej spowodowało czasowe utrudnienia w ruchu i przerwę w dostawie wody dla części mieszkańców.",
        content:
            "Do awarii sieci wodociągowej doszło w centrum Biłgoraja, w rejonie ul. Kościuszki. Na miejscu pracują służby techniczne, które zabezpieczają teren i prowadzą naprawę uszkodzonego odcinka instalacji. W związku z prowadzonymi pracami kierowcy muszą liczyć się z utrudnieniami, a część okolicznych budynków została czasowo pozbawiona dostępu do wody. Według wstępnych informacji usunięcie awarii może potrwać kilka godzin.",
        category: "emergency",
        severity: "medium",
        location: "Biłgoraj, ul. Kościuszki",
        coordinates: { lat: 50.5418, lng: 22.7209 },
        timestamp: minutesAgo(181),
        imageUrl: "https://images.unsplash.com/photo-1547683905-f686c993aae5?w=800&q=80",
        isBreaking: false,
        isLive: false,
        views: 742,
        comments: 9,
    },
];

export const liveFeedItems = [
    {
        id: "lf1",
        text: "Policja informuje o ruchu wahadłowym na DK74 pod Frampolem",
        time: "2 min temu",
        isNew: true,
    },
    {
        id: "lf2",
        text: "Strażacy zakończyli lokalizację pożaru budynku gospodarczego w Tarnogrodzie",
        time: "6 min temu",
        isNew: true,
    },
    {
        id: "lf3",
        text: "Trwa usuwanie rozbitych pojazdów z jezdni po wypadku pod Frampolem",
        time: "11 min temu",
        isNew: false,
    },
    {
        id: "lf4",
        text: "Biłgorajska policja potwierdza zatrzymanie kierowcy po pościgu w rejonie ul. Krzeszowskiej",
        time: "17 min temu",
        isNew: false,
    },
    {
        id: "lf5",
        text: "IMGW podtrzymuje ostrzeżenie burzowe dla całego powiatu biłgorajskiego",
        time: "23 min temu",
        isNew: false,
    },
    {
        id: "lf6",
        text: "W centrum Biłgoraja trwają prace przy usuwaniu awarii wodociągu",
        time: "31 min temu",
        isNew: false,
    },
    {
        id: "lf7",
        text: "Policja zabezpiecza monitoring po nocnym włamaniu do sklepu w Józefowie",
        time: "39 min temu",
        isNew: false,
    },
    {
        id: "lf8",
        text: "Służby apelują o ostrożność na drogach powiatu z uwagi na możliwe opady i silny wiatr",
        time: "46 min temu",
        isNew: false,
    },
];

export function formatTimeAgo(date: Date): string {
    const seconds = Math.floor((new Date().getTime() - date.getTime()) / 1000);
    if (seconds < 60) return `${seconds}s temu`;
    const minutes = Math.floor(seconds / 60);
    if (minutes < 60) return `${minutes} min temu`;
    const hours = Math.floor(minutes / 60);
    if (hours < 24) return `${hours} godz temu`;
    return `${Math.floor(hours / 24)} d temu`;
}

export function getSeverityColor(severity: string) {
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

export function getSeverityLabel(severity: string) {
    switch (severity) {
        case "critical":
            return "Krytyczny";
        case "high":
            return "Wysoki";
        case "medium":
            return "Średni";
        case "low":
            return "Niski";
        default:
            return severity;
    }
}

export function getCategoryLabel(category: string) {
    return categories.find((c) => c.id === category)?.label || category;
}