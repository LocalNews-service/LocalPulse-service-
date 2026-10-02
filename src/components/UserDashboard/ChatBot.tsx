
import { useState, useRef, useEffect } from "react";
import { Send, Bot, Loader2, Minimize2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { ScrollArea } from "@/components/ui/scroll-area";
import { cn } from "@/lib/utils";

interface Message {
    role: "user" | "bot";
    content: string;
}

export function ChatBot() {
    const [messages, setMessages] = useState<Message[]>([
        {
            role: "bot",
            content:
                "Cześć! Jestem asystentem AktualnościSubmitter. Pomogę Ci w panelu CMS: nowe zgłoszenia, mapa, statusy i historia. O co chodzi?",
        },
    ]);
    const [input, setInput] = useState("");
    const [isLoading, setIsLoading] = useState(false);
    const [isOpen, setIsOpen] = useState(false);
    const scrollRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (scrollRef.current) {
            scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
        }
    }, [messages, isLoading]);

    const handleSend = async () => {
        if (!input.trim() || isLoading) return;

        const userMsg = input.trim();
        setInput("");
        setMessages((prev) => [...prev, { role: "user", content: userMsg }]);
        setIsLoading(true);

        try {
            const response = await fetch("/api/chatbot", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ question: userMsg }),
            });
            const data = await response.json();
            if (!response.ok) {
                throw new Error(data.error ?? "Błąd");
            }
            setMessages((prev) => [
                ...prev,
                { role: "bot", content: data.answer ?? "Brak odpowiedzi." },
            ]);
        } catch {
            setMessages((prev) => [
                ...prev,
                {
                    role: "bot",
                    content:
                        "Przepraszam, nie udało się uzyskać odpowiedzi. Sprawdź połączenie lub uruchom serwer API.",
                },
            ]);
        } finally {
            setIsLoading(false);
        }
    };

    if (!isOpen) {
        return (
            <Button
                onClick={() => setIsOpen(true)}
                className="fixed bottom-6 right-6 rounded-full h-14 w-14 shadow-2xl z-50 bg-primary text-white hover:bg-primary/90"
                aria-label="Otwórz asystenta AI"
            >
                <Bot className="h-6 w-6" />
            </Button>
        );
    }

    return (
        <Card
            className={cn(
                "flex flex-col shadow-2xl border-none bg-card animate-in slide-in-from-bottom-4 duration-300",
                "fixed bottom-6 right-6 w-[350px] md:w-[400px] h-[550px] z-50 rounded-[2rem]"
            )}
        >
            <CardHeader className="p-5 border-b flex flex-row items-center justify-between bg-slate-50/50">
                <div className="flex items-center gap-3">
                    <div className="bg-primary rounded-xl p-2 shrink-0">
                        <Bot className="h-5 w-5 text-white" />
                    </div>
                    <div>
                        <CardTitle className="text-sm font-headline font-black">
                            Asystent AI
                        </CardTitle>
                        <p className="text-[10px] text-emerald-500 font-bold uppercase tracking-wider flex items-center gap-1">
                            <span className="h-1.5 w-1.5 rounded-full bg-emerald-500 animate-pulse" />{" "}
                            Online
                        </p>
                    </div>
                </div>
                <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => setIsOpen(false)}
                    className="h-8 w-8 rounded-full"
                >
                    <Minimize2 className="h-4 w-4" />
                </Button>
            </CardHeader>

            <CardContent className="flex-1 p-0 overflow-hidden min-h-0">
                <ScrollArea className="h-full p-4">
                    <div ref={scrollRef} className="space-y-4">
                        {messages.map((msg, i) => (
                            <div
                                key={i}
                                className={cn(
                                    "flex",
                                    msg.role === "user" ? "justify-end" : "justify-start"
                                )}
                            >
                                <div
                                    className={cn(
                                        "max-w-[85%] p-4 rounded-3xl text-sm leading-relaxed",
                                        msg.role === "user"
                                            ? "bg-primary text-white rounded-tr-none shadow-lg shadow-primary/10"
                                            : "bg-slate-100 text-slate-800 rounded-tl-none"
                                    )}
                                >
                                    {msg.content}
                                </div>
                            </div>
                        ))}
                        {isLoading && (
                            <div className="flex justify-start">
                                <div className="bg-slate-100 p-4 rounded-3xl rounded-tl-none flex items-center gap-3">
                                    <Loader2 className="h-4 w-4 animate-spin text-primary" />
                                    <span className="text-xs text-slate-400 font-bold italic">
                                        Asystent pisze...
                                    </span>
                                </div>
                            </div>
                        )}
                    </div>
                </ScrollArea>
            </CardContent>

            <CardFooter className="p-4 border-t bg-slate-50/30">
                <form
                    className="flex w-full gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        handleSend();
                    }}
                >
                    <Input
                        placeholder="W czym mogę pomóc?"
                        value={input}
                        onChange={(e) => setInput(e.target.value)}
                        disabled={isLoading}
                        className="flex-1 focus-visible:ring-primary rounded-2xl h-12 bg-white border-none shadow-inner"
                    />
                    <Button
                        type="submit"
                        size="icon"
                        disabled={isLoading || !input.trim()}
                        className="rounded-2xl h-12 w-12 shadow-lg"
                    >
                        <Send className="h-4 w-4" />
                    </Button>
                </form>
            </CardFooter>
        </Card>
    );
}
