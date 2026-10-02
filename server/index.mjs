import "dotenv/config";
import { createApp } from "./app.mjs";

process.on("unhandledRejection", (err) => {
  console.error("[auth-api] Nieobsłużony błąd:", err?.message ?? err);
});

const PORT = Number(process.env.AUTH_API_PORT ?? 3001);
const app = createApp();

const server = app.listen(PORT, () => {
  console.log(`[auth-api] http://localhost:${PORT}`);
});

server.on("error", (err) => {
  if (err.code === "EADDRINUSE") {
    console.error(
      `[auth-api] Port ${PORT} jest zajęty. Zatrzymaj stary proces (np. taskkill /PID <pid> /F) i uruchom ponownie npm run dev.`
    );
    process.exit(1);
  }
  throw err;
});
