import { z } from "zod";

export const RegisterSchema = z
  .object({
    name: z
      .string()
      .trim()
      .min(2, "Imię musi mieć minimum 2 znaki")
      .max(50, "Imię jest za długie"),

    email: z
      .string()
      .trim()
      .toLowerCase()
      .email("Podaj poprawny adres email"),

    password: z
      .string()
      .min(12, "Hasło musi mieć minimum 12 znaków")
      .regex(/[A-Z]/, "Hasło musi zawierać wielką literę")
      .regex(/[a-z]/, "Hasło musi zawierać małą literę")
      .regex(/[0-9]/, "Hasło musi zawierać cyfrę")
      .regex(
        /[!@#$%^&*()_+\-=[\]{};':"\\|,.<>/?]/,
        "Hasło musi zawierać znak specjalny"
      ),

    confirmPassword: z.string(),

    acceptTerms: z.boolean().refine((value) => value === true, {
      message: "Musisz zaakceptować regulamin",
    }),
  })
  .refine((data) => data.password === data.confirmPassword, {
    path: ["confirmPassword"],
    message: "Hasła nie są identyczne",
  });

export type RegisterFormData = z.infer<typeof RegisterSchema>;
