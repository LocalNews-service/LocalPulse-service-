import { Navigate } from "react-router-dom";
import GuestOnlyRoute from "@/components/GuestOnlyRoute";

/** Panel logowania redaktora — docelowo osobny flow; tymczasowo przekierowanie na /login */
export default function EditorPage() {
  return (
    <GuestOnlyRoute>
      <Navigate to="/login?mode=login&redirect=/red" replace />
    </GuestOnlyRoute>
  );
}
