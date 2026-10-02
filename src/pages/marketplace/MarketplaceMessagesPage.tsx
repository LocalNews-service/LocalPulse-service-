import { FormEvent, useState } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { MessageSquare, Send } from "lucide-react";
import Header from "@/components/Header";
import Footer from "@/components/footer";
import SEOHead from "@/components/SEOHead";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAuth } from "@/contexts/AuthContext";
import { fetchMarketplaceConversations, fetchMarketplaceMessages, sendMarketplaceMessage } from "@/Api/service/marketplace.service";
import { toast } from "sonner";

export default function MarketplaceMessagesPage() {
  const { token, user } = useAuth();
  const queryClient = useQueryClient();
  const [selectedUserId, setSelectedUserId] = useState<string | null>(null);
  const [message, setMessage] = useState("");

  const conversations = useQuery({
    queryKey: ["marketplace-conversations"],
    enabled: Boolean(token),
    queryFn: () => fetchMarketplaceConversations(token!),
  });

  const messages = useQuery({
    queryKey: ["marketplace-messages", selectedUserId],
    enabled: Boolean(token && selectedUserId),
    queryFn: () => fetchMarketplaceMessages(token!, selectedUserId!),
  });

  const send = useMutation({
    mutationFn: () => {
      if (!token || !selectedUserId) throw new Error("Wybierz rozmowę");
      return sendMarketplaceMessage(token, { receiverId: selectedUserId, message });
    },
    onSuccess: () => {
      setMessage("");
      queryClient.invalidateQueries({ queryKey: ["marketplace-messages", selectedUserId] });
      queryClient.invalidateQueries({ queryKey: ["marketplace-conversations"] });
    },
    onError: (err: Error) => toast.error(err.message),
  });

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (!message.trim()) return;
    send.mutate();
  };

  return (
    <div className="min-h-screen bg-background">
      <SEOHead title="Wiadomości – Lokalno" description="Komunikator marketplace." />
      <Header />
      <main className="container py-8">
        <div className="mb-6 flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-black">Wiadomości</h1>
            <p className="text-muted-foreground">Komunikator ofert w stylu OLX.</p>
          </div>
          <Button asChild variant="outline"><Link to="/ads">Wróć do ogłoszeń</Link></Button>
        </div>

        {!token ? (
          <div className="rounded-3xl border p-10 text-center"><MessageSquare className="mx-auto mb-3 h-12 w-12 text-muted-foreground" /><h2 className="font-black">Zaloguj się, aby zobaczyć wiadomości.</h2></div>
        ) : (
          <div className="grid min-h-[60vh] overflow-hidden rounded-3xl border bg-card shadow-sm md:grid-cols-[320px_1fr]">
            <aside className="border-b md:border-b-0 md:border-r">
              <div className="border-b p-4 font-black">Rozmowy</div>
              {conversations.data?.length ? conversations.data.map((conv) => (
                <button key={conv.user.id} onClick={() => setSelectedUserId(conv.user.id)} className={`block w-full border-b p-4 text-left text-sm hover:bg-accent ${selectedUserId === conv.user.id ? "bg-accent" : ""}`}>
                  <b>{conv.user.name}</b>
                  <p className="line-clamp-1 text-muted-foreground">{conv.lastMessage}</p>
                </button>
              )) : <p className="p-4 text-sm text-muted-foreground">Brak rozmów. Wyślij wiadomość z karty ogłoszenia.</p>}
            </aside>

            <section className="flex min-h-[60vh] flex-col">
              {!selectedUserId ? (
                <div className="flex flex-1 items-center justify-center text-center text-muted-foreground">Wybierz rozmowę</div>
              ) : (
                <>
                  <div className="flex-1 space-y-3 overflow-y-auto p-4">
                    {messages.data?.map((msg) => {
                      const mine = msg.sender.id === user?.id;
                      return <div key={msg.id} className={`flex ${mine ? "justify-end" : "justify-start"}`}><div className={`max-w-[75%] rounded-2xl px-4 py-2 text-sm ${mine ? "bg-primary text-primary-foreground" : "bg-muted"}`}>{msg.message}<p className="mt-1 text-[10px] opacity-70">{new Date(msg.createdAt).toLocaleString("pl-PL")}</p></div></div>;
                    })}
                  </div>
                  <form onSubmit={submit} className="flex gap-2 border-t p-4">
                    <Input value={message} onChange={(e) => setMessage(e.target.value)} placeholder="Napisz wiadomość…" />
                    <Button disabled={send.isPending}><Send className="h-4 w-4" /></Button>
                  </form>
                </>
              )}
            </section>
          </div>
        )}
      </main>
      <Footer />
    </div>
  );
}
