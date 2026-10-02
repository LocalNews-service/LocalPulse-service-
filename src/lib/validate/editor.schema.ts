import { z } from "zod";

export const editorLoginSchema = z.object({
    email: z
        .string()
        .email("Nieprawidłowy adres email"),

    password: z
        .string()
        .min(8, "Hasło jest wymagane"),
});

export type EditorLoginData =
    z.infer<typeof editorLoginSchema>;