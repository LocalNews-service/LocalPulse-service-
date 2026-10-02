
export type SubmissionStatus = 'odrzucone' | 'czeka na realizację' | 'zatwierdzone' | 'wrzucone na serwis';

export interface NewsSubmission {
    id: string;
    name: string;
    email: string;
    phone: string;
    locationName: string;
    coordinates: { lat: number; lng: number };
    description: string;
    images: string[];
    date: string;
    time: string;
    status: SubmissionStatus;
    articleLink?: string;
    createdAt: string;
}
