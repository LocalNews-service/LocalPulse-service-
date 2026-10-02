import { z } from "zod";

export const RegisterSchema = z.object({
    email: z
        .string()
        .trim()
        .toLowerCase()
        .email("Niepoprawny adres email"),

    password: z
        .string()
        .min(12, "Hasło musi mieć minimum 12 znaków")
        .max(128)
        .regex(/[A-Z]/, "Brak wielkiej litery")
        .regex(/[a-z]/, "Brak małej litery")
        .regex(/[0-9]/, "Brak cyfry")
        .regex(
            /[!@#$%^&*()_+\-=[\]{};':"\\|,.<>/?]/,
            "Brak znaku specjalnego"
        ),
});