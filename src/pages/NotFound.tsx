import { useLocation, Link } from "react-router-dom";
import { useEffect } from "react";
import { ArrowLeft, Home } from "lucide-react";
import pl from "@/i18n/pl";

const NotFound = () => {
    const location = useLocation();

    useEffect(() => {
        console.error("404 Error:", location.pathname);
    }, [location.pathname]);

    return (
        <div className="relative flex min-h-screen items-center justify-center overflow-hidden bg-primary px-6">
            {/* Tło */}
            <img
                src="/assets/bilgo.jpg"
                alt="Biłgoraj"
                className="absolute inset-0 h-full w-full object-cover brightness-[0.8]"
            />

            <div className="absolute inset-0 bg-gradient-to-b from-primary/50 via-primary/80 to-primary" />

            {/* Duże 404 */}
            <div className="pointer-events-none absolute select-none text-[180px] font-black text-white/5 md:text-[320px]">
                404
            </div>

            <div className="relative z-10 mx-auto max-w-2xl text-center">
                {/* Logo */}
                <Link
                    to="/"
                    className="mb-12 inline-flex items-center gap-3"
                >
                    <div className="h-10 w-10 rounded-full bg-white/20 ring-2 ring-white/40" />

                    <span className="text-3xl font-black tracking-tight text-white">
                        {pl.branding.logoPrefix}
                        <span className="text-white/80">{pl.branding.logoSuffix}</span>
                    </span>
                </Link>


                <h1 className="mb-6 text-5xl font-black tracking-tight text-white md:text-7xl">
                    {pl.notFound.heading}
                </h1>

                <p className="mx-auto mb-10 max-w-xl text-lg text-slate-300">
                    Adres{" "}
                    <span className="font-semibold text-white">
                        {location.pathname}
                    </span>{" "}
                    {pl.notFound.message}
                </p>

                <div className="flex flex-col justify-center gap-4 sm:flex-row">
                    <Link
                        to="/"
                        className="inline-flex items-center justify-center gap-2 rounded-xl bg-white px-6 py-3 font-semibold text-primary transition hover:bg-white/90"
                    >
                        <Home className="h-4 w-4" />
                        {pl.notFound.backHome}
                    </Link>

                    <button
                        onClick={() => window.history.back()}
                        className="inline-flex items-center justify-center gap-2 rounded-xl border border-white/10 bg-white/5 px-6 py-3 font-semibold text-white backdrop-blur transition hover:bg-white/10"
                    >
                        <ArrowLeft className="h-4 w-4" />
                        {pl.notFound.goBack}
                    </button>
                </div>
            </div>
        </div>
    );
};

export default NotFound;