import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import Button from "../common/Button";
import Input from "../common/Input";

import {
    editorLoginSchema,
    EditorLoginData,
} from "@/lib/validate/editor.schema.ts";

export default function EditorLoginForm() {
    const {
        register,
        handleSubmit,
        formState: { errors, isSubmitting },
    } = useForm<EditorLoginData>({
        resolver: zodResolver(editorLoginSchema),
    });

    const onSubmit = async (
        data: EditorLoginData
    ) => {
        console.log(data);

        // TODO:
        // await loginEditor(data)
    };

    return (
        <form
            onSubmit={handleSubmit(onSubmit)}
            className="
        flex w-full flex-col gap-4
        rounded-xl bg-white
        px-10 pb-6 pt-12
        shadow-xl
      "
        >
            <div className="text-center">
                <h1 className="text-2xl font-bold">
                    Logowanie redaktora
                </h1>

                <p className="mt-2 text-sm text-zinc-500">
                    Zaloguj się do panelu redakcyjnego.
                </p>
            </div>

            <Input
                label="Email"
                type="email"
                placeholder="redaktor@portal.pl"
                error={errors.email?.message}
                {...register("email")}
            />

            <Input
                label="Hasło"
                type="password"
                placeholder="********"
                error={errors.password?.message}
                {...register("password")}
            />

            <Button
                type="submit"
                disabled={isSubmitting}
            >
                Zaloguj jako redaktor
            </Button>
        </form>
    );
}