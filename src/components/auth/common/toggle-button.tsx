"use client";
import AuthToggle from "@/components/ui/AuthToggleSlider.tsx";
import { useState } from "react";

import LoginForm from "../templates/login-component.tsx";
import RegisterForm from "../templates/register-template.tsx";

export default function AuthPage() {
    const [mode, setMode] = useState<"login" | "register">("login");

    return (
        <div className="flex min-h-screen items-center justify-center bg-zinc-100 p-4">
            <div className="w-full max-w-md">
                <AuthToggle
                    mode={mode}
                    onChange={setMode}
                />

                {mode === "login" ? (
                    <LoginForm />
                ) : (
                    <RegisterForm />
                )}
            </div>
        </div>
    );
}