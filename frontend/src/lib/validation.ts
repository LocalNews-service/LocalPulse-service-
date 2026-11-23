import { z } from "zod";

export const loginSchema = z.object({
  email: z.string().trim().toLowerCase().email("Podaj poprawny adres email"),
  password: z.string().min(8, "Hasło musi mieć minimum 8 znaków").max(128, "Hasło jest za długie"),
});

export const registerSchema = z
  .object({
    name: z.string().trim().min(2, "Imię musi mieć minimum 2 znaki").max(50, "Imię jest za długie"),
    email: z.string().trim().toLowerCase().email("Podaj poprawny adres email"),
    password: z
      .string()
      .min(12, "Hasło musi mieć minimum 12 znaków")
      .regex(/[A-Z]/, "Hasło musi zawierać wielką literę")
      .regex(/[a-z]/, "Hasło musi zawierać małą literę")
      .regex(/[0-9]/, "Hasło musi zawierać cyfrę")
      .regex(/[!@#$%^&*()_+\-=[\]{};':"\\|,.<>/?]/, "Hasło musi zawierać znak specjalny"),
    confirmPassword: z.string(),
    acceptTerms: z.boolean().refine((value) => value === true, {
      message: "Musisz zaakceptować regulamin",
    }),
  })
  .refine((data) => data.password === data.confirmPassword, {
    path: ["confirmPassword"],
    message: "Hasła nie są identyczne",
  });

export const editorLoginSchema = z.object({
  email: z.string().email("Nieprawidłowy adres email"),
  password: z.string().min(8, "Hasło jest wymagane"),
});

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

export const classifiedSchema = z.object({
  title: z.string().min(5, "Tytuł musi mieć min. 5 znaków").max(120),
  description: z.string().min(20, "Opis musi mieć min. 20 znaków").max(5000),
  category: z.string().min(2, "Wybierz kategorię").max(60),
  price: z.string().max(40).optional(),
  location: z.string().min(2, "Podaj lokalizację").max(120),
  contactPhone: z.string().max(20).optional(),
  contactEmail: z.string().email("Nieprawidłowy adres e-mail").optional().or(z.literal("")),
});

export const businessSchema = z.object({
  name: z.string().min(2, "Nazwa musi mieć min. 2 znaki").max(120),
  description: z.string().min(20, "Opis musi mieć min. 20 znaków").max(5000),
  category: z.string().min(2, "Wybierz kategorię").max(60),
  address: z.string().min(5, "Podaj adres").max(200),
  phone: z.string().max(20).optional(),
  email: z.string().email("Nieprawidłowy adres e-mail").optional().or(z.literal("")),
  website: z.string().url("Nieprawidłowy adres strony").optional().or(z.literal("")),
});

export const marketplaceAdSchema = z.object({
  title: z.string().trim().min(5, "Tytuł musi mieć min. 5 znaków").max(120),
  description: z.string().trim().min(20, "Opis musi mieć min. 20 znaków").max(10000),
  price: z.coerce.number().min(0, "Cena nie może być ujemna").max(99_999_999),
  city: z.string().trim().min(2, "Podaj miejscowość").max(100),
  categoryName: z.string().optional(),
  categoryId: z.string().optional(),
  type: z.enum(["SELL", "BUY", "COMMUNITY"]),
  condition: z.enum([
    "NEW",
    "USED_LIKE_NEW",
    "USED_GOOD",
    "USED_FAIR",
    "DAMAGED",
    "NOT_APPLICABLE",
  ]),
});

export const postSchema = z.object({
  title: z.string().min(5, "Tytuł musi mieć min. 5 znaków"),
  summary: z.string().min(10, "Lead musi mieć min. 10 znaków"),
  content: z.string().min(20, "Treść musi mieć min. 20 znaków"),
  categoryId: z.string().min(1, "Wybierz kategorię"),
  severity: z.enum(["low", "medium", "high", "critical"]),
  location: z.string().min(2, "Podaj lokalizację"),
  lat: z.coerce.number(),
  lng: z.coerce.number(),
});

export const settingsSchema = z.object({
  displayName: z.string().max(80).optional(),
  notifyOnSubmission: z.boolean().optional(),
  defaultCategoryId: z.string().nullable().optional(),
  emailSignature: z.string().max(2000).nullable().optional(),
});

export type LoginForm = z.infer<typeof loginSchema>;
export type RegisterForm = z.infer<typeof registerSchema>;
export type SubmissionForm = z.infer<typeof submissionSchema>;
export type ClassifiedForm = z.infer<typeof classifiedSchema>;
export type BusinessForm = z.infer<typeof businessSchema>;
export type MarketplaceAdForm = z.infer<typeof marketplaceAdSchema>;
export type PostForm = z.infer<typeof postSchema>;

export interface FieldIssue {
  field: string;
  message: string;
}

export function collectIssues(error: z.ZodError): FieldIssue[] {
  return error.issues.map((issue) => ({
    field: issue.path.join("."),
    message: issue.message,
  }));
}
