// components/calendar/event-calendar.tsx

import { useMemo, useState } from "react";
import {
    ChevronLeft,
    ChevronRight,
    CalendarDays,
} from "lucide-react";

import { cn } from "@/lib/utils";

import {
    Tooltip,
    TooltipContent,
    TooltipProvider,
    TooltipTrigger,
} from "@/components/ui/tooltip";

import { Card } from "@/components/ui/card";

import { useQuery } from "@tanstack/react-query";

type CalendarEvent = {
    id: number;
    title: string;
    description: string;
    date: string; // YYYY-MM-DD
    color?: string;
};

const DAYS = ["Pn", "Wt", "Śr", "Cz", "Pt", "So", "N"];

const MONTHS = [
    "styczeń",
    "luty",
    "marzec",
    "kwiecień",
    "maj",
    "czerwiec",
    "lipiec",
    "sierpień",
    "wrzesień",
    "październik",
    "listopad",
    "grudzień",
];

async function fetchEvents(
    year: number,
    month: number
): Promise<CalendarEvent[]> {
    const response = await fetch(
        `/api/events?year=${year}&month=${month + 1}`
    );

    if (!response.ok) {
        throw new Error("Błąd pobierania wydarzeń");
    }

    return response.json();
}

export default function EventCalendar() {
    const [date, setDate] = useState(new Date());

    const year = date.getFullYear();
    const month = date.getMonth();

    const { data: events = [] } = useQuery({
        queryKey: ["calendar-events", year, month],
        queryFn: () => fetchEvents(year, month),
    });

    const eventMap = useMemo(() => {
        const map: Record<string, CalendarEvent[]> = {};

        events.forEach((event) => {
            if (!map[event.date]) {
                map[event.date] = [];
            }

            map[event.date].push(event);
        });

        return map;
    }, [events]);

    const days = useMemo(() => {
        const firstDay = new Date(year, month, 1);
        const lastDay = new Date(year, month + 1, 0);

        const firstWeekDay =
            firstDay.getDay() === 0 ? 6 : firstDay.getDay() - 1;

        const totalDays = lastDay.getDate();

        const cells = [];

        for (let i = 0; i < firstWeekDay; i++) {
            cells.push(null);
        }

        for (let day = 1; day <= totalDays; day++) {
            cells.push(day);
        }

        return cells;
    }, [month, year]);

    const previousMonth = () => {
        setDate(new Date(year, month - 1, 1));
    };

    const nextMonth = () => {
        setDate(new Date(year, month + 1, 1));
    };

    return (
        <Card className="w-[260px] overflow-hidden rounded-none border shadow-sm">
            {/* HEADER */}
            <div className="flex items-center justify-between bg-[#0d66d0] px-3 py-2 text-white">
                <div className="flex items-center gap-2 text-lg font-semibold">
                    <CalendarDays size={18} />
                    Wydarzenia
                </div>

                <div className="h-3 w-3 rounded-full bg-red-500" />
            </div>

            {/* MONTH NAVIGATION */}
            <div className="flex items-center justify-between bg-[#1d76dd] px-2 py-1 text-sm font-medium text-white">
                <button
                    onClick={previousMonth}
                    className="rounded p-1 hover:bg-white/20"
                >
                    <ChevronLeft size={16} />
                </button>

                <span>
          {MONTHS[month]} {year}
        </span>

                <button
                    onClick={nextMonth}
                    className="rounded p-1 hover:bg-white/20"
                >
                    <ChevronRight size={16} />
                </button>
            </div>

            {/* WEEK DAYS */}
            <div className="grid grid-cols-7 border-b bg-[#f6f6f6] text-center text-xs text-muted-foreground">
                {DAYS.map((day) => (
                    <div key={day} className="border-r py-1 last:border-r-0">
                        {day}
                    </div>
                ))}
            </div>

            {/* CALENDAR */}
            <TooltipProvider delayDuration={100}>
                <div className="grid grid-cols-7">
                    {days.map((day, index) => {
                        if (!day) {
                            return (
                                <div
                                    key={index}
                                    className="h-[34px] border-b border-r bg-white"
                                />
                            );
                        }

                        const fullDate = `${year}-${String(month + 1).padStart(
                            2,
                            "0"
                        )}-${String(day).padStart(2, "0")}`;

                        const dayEvents = eventMap[fullDate] || [];

                        return (
                            <Tooltip key={fullDate}>
                                <TooltipTrigger asChild>
                                    <button
                                        className={cn(
                                            "relative flex h-[34px] items-start justify-start border-b border-r bg-white p-1 text-sm transition hover:bg-orange-50",
                                            dayEvents.length > 0 &&
                                            "bg-orange-100 font-semibold text-black"
                                        )}
                                    >
                                        {day}

                                        {/* EVENT MARKERS */}
                                        {dayEvents.length > 0 && (
                                            <div className="absolute bottom-1 right-1 flex gap-[2px]">
                                                {dayEvents.slice(0, 3).map((event) => (
                                                    <div
                                                        key={event.id}
                                                        className="h-1.5 w-1.5 rounded-full"
                                                        style={{
                                                            background: event.color || "#f97316",
                                                        }}
                                                    />
                                                ))}
                                            </div>
                                        )}
                                    </button>
                                </TooltipTrigger>

                                {dayEvents.length > 0 && (
                                    <TooltipContent
                                        side="top"
                                        className="max-w-[250px]"
                                    >
                                        <div className="space-y-2">
                                            {dayEvents.map((event) => (
                                                <div key={event.id}>
                                                    <div className="flex items-center gap-2 font-semibold">
                                                        <div
                                                            className="h-2 w-2 rounded-full"
                                                            style={{
                                                                background: event.color || "#f97316",
                                                            }}
                                                        />

                                                        {event.title}
                                                    </div>

                                                    <p className="mt-1 text-xs text-muted-foreground">
                                                        {event.description}
                                                    </p>
                                                </div>
                                            ))}
                                        </div>
                                    </TooltipContent>
                                )}
                            </Tooltip>
                        );
                    })}
                </div>
            </TooltipProvider>
        </Card>
    );
}