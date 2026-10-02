import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import ProtectedRoute from "./ProtectedRoute";

const mockUseAuth = vi.fn();

vi.mock("@/contexts/AuthContext", () => ({
  useAuth: () => mockUseAuth(),
}));

describe("ProtectedRoute", () => {
  beforeEach(() => {
    mockUseAuth.mockReset();
  });

  it("pokazuje loader podczas ładowania", () => {
    mockUseAuth.mockReturnValue({
      isAuthenticated: false,
      isLoading: true,
      isAdmin: false,
    });

    render(
      <MemoryRouter initialEntries={["/user"]}>
        <ProtectedRoute>
          <div>Treść chroniona</div>
        </ProtectedRoute>
      </MemoryRouter>
    );

    expect(screen.getByText(/Sprawdzanie uprawnień/i)).toBeInTheDocument();
  });

  it("przekierowuje niezalogowanego na /login", () => {
    mockUseAuth.mockReturnValue({
      isAuthenticated: false,
      isLoading: false,
      isAdmin: false,
    });

    render(
      <MemoryRouter initialEntries={["/user/new"]}>
        <Routes>
          <Route
            path="/user/new"
            element={
              <ProtectedRoute>
                <div>Treść chroniona</div>
              </ProtectedRoute>
            }
          />
          <Route path="/login" element={<div>Strona logowania</div>} />
        </Routes>
      </MemoryRouter>
    );

    expect(screen.getByText("Strona logowania")).toBeInTheDocument();
  });

  it("renderuje dzieci gdy użytkownik zalogowany", () => {
    mockUseAuth.mockReturnValue({
      isAuthenticated: true,
      isLoading: false,
      isAdmin: false,
      isEditor: false,
      user: { id: "u1", email: "user@example.com", role: "user" },
    });

    render(
      <MemoryRouter>
        <ProtectedRoute>
          <div>Treść chroniona</div>
        </ProtectedRoute>
      </MemoryRouter>
    );

    expect(screen.getByText("Treść chroniona")).toBeInTheDocument();
  });
});
