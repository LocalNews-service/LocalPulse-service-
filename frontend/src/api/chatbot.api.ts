import { request } from "./client";

export function askChatbot(question: string): Promise<{ answer: string }> {
  return request<{ answer: string }>("/chatbot", { method: "POST", body: { question } });
}
