export type SubmissionStatus =
  | "czeka na realizację"
  | "zatwierdzone"
  | "wrzucone na serwis"
  | "odrzucone";

export interface MockSubmission {
  id: string;
  status: SubmissionStatus;
  date: string;
  time: string;
  locationName: string;
  description: string;
  images: string[];
  articleLink?: string;
}

export const mockSubmissions: MockSubmission[] = [
  {
    id: "1",
    status: "wrzucone na serwis",
    date: "2026-05-28",
    time: "14:30",
    locationName: "Rynek w Biłgoraju",
    description: "Koncert lokalnych artystów — relacja z miejsca wydarzenia.",
    images: ["https://picsum.photos/seed/news1/800/600"],
    articleLink: "/artykuly/koncert-rynek",
  },
  {
    id: "2",
    status: "czeka na realizację",
    date: "2026-06-01",
    time: "09:15",
    locationName: "Osiedle Słoneczne",
    description: "Remont chodnika — zgłoszenie mieszkańców.",
    images: ["https://picsum.photos/seed/news2/800/600"],
  },
  {
    id: "3",
    status: "odrzucone",
    date: "2026-05-20",
    time: "18:00",
    locationName: "Park Miejski",
    description: "Zgłoszenie bez wystarczających materiałów foto.",
    images: ["https://picsum.photos/seed/news3/800/600"],
  },
];
