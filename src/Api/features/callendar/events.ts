// app/api/events/route.ts
// NEXT.JS APP ROUTER API

import { NextResponse } from "next/server";

export async function GET(request: Request) {
    const { searchParams } = new URL(request.url);

    const year = searchParams.get("year");
    const month = searchParams.get("month");

    // przykładowe dane
    const events = [
        {
            id: 1,
            title: "Spotkanie administracji",
            description: "Omówienie zmian systemowych",
            date: `${year}-${month?.padStart(2, "0")}-05`,
            color: "#ef4444",
        },
        {
            id: 2,
            title: "Event PvP",
            description: "Turniej arena 2v2",
            date: `${year}-${month?.padStart(2, "0")}-10`,
            color: "#f97316",
        },
        {
            id: 3,
            title: "Aktualizacja serwera",
            description: "Nowe funkcje i poprawki",
            date: `${year}-${month?.padStart(2, "0")}-15`,
            color: "#3b82f6",
        },
        {
            id: 4,
            title: "Boss świata",
            description: "Spawn bossa o 18:00",
            date: `${year}-${month?.padStart(2, "0")}-15`,
            color: "#22c55e",
        },
    ];

    return NextResponse.json(events);
}