import { z } from "zod";

export const LoginSchema = z.object({
    email: z
        .string()
        .trim()
        .toLowerCase()
        .email("Podaj poprawny adres email"),

    password: z
        .string()
        .min(12, "Hasło musi mieć minimum 12 znaków")
        .regex(/[A-Z]/, "Brak wielkiej litery")
        .regex(/[a-z]/, "Brak małej litery")
        .regex(/[0-9]/, "Brak cyfry")
        .regex(
            /[!@#$%^&*()_+\-=[\]{};':"\\|,.<>/?]/,
            "Brak znaku specjalnego"
        ),
});

export type LoginFormData = z.infer<typeof LoginSchema>;