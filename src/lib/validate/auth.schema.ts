import { z } from "zod";

export const LoginSchema = z.object({
  email: z
    .string()
    .trim()
    .toLowerCase()
    .email("Podaj poprawny adres email"),

  password: z
    .string()
    .min(8, "Hasło musi mieć minimum 8 znaków")
    .max(128, "Hasło jest za długie"),
});

export type LoginFormData = z.infer<typeof LoginSchema>;
