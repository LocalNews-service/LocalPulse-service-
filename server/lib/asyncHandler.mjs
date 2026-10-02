export function asyncHandler(handler) {
  return (req, res, next) => {
    Promise.resolve(handler(req, res, next)).catch((err) => {
      console.error("[api]", err?.message ?? err);
      if (res.headersSent) return next(err);

      if (err?.message?.includes("DATABASE_URL")) {
        return res.status(503).json({
          error: "Skonfiguruj DATABASE_URL w pliku .env (Neon PostgreSQL).",
          code: "NO_DATABASE",
        });
      }

      if (err?.code?.startsWith("P")) {
        return res.status(503).json({
          error: "Baza danych jest niedostępna. Sprawdź connection string Neon.",
          code: "DATABASE_ERROR",
        });
      }

      return res.status(500).json({
        error: "Błąd serwera",
        code: "INTERNAL_ERROR",
      });
    });
  };
}
