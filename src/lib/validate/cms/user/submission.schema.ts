import { z } from "zod";

export const submissionSchema = z.object({
    name: z.string().min(2, "Imię musi mieć min. 2 znaki"),
    email: z.string().email("Nieprawidłowy adres e-mail"),
    phone: z.string().min(9, "Podaj prawidłowy numer telefonu"),
    locationName: z.string().min(3, "Podaj słowny opis miejsca"),
    lat: z.number({ required_error: "Zaznacz miejsce na mapie" }),
    lng: z.number({ required_error: "Zaznacz miejsce na mapie" }),
    description: z.string().min(10, "Opis musi być dłuższy"),
    date: z.string().min(1, "Wybierz datę"),
    time: z.string().min(1, "Wybierz godzinę"),
});

export type SubmissionFormData = z.infer<typeof submissionSchema>;
