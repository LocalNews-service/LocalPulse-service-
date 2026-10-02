import { lazy, Suspense } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";
import { Auth0Provider } from "@auth0/auth0-react";
import { AuthProvider } from "@/contexts/AuthContext";
import { AUTH0_CONFIG, isAuth0Configured } from "@/config/auth";
import { Toaster as Sonner } from "@/components/ui/sonner";
import { Toaster } from "@/components/ui/toaster";
import { TooltipProvider } from "@/components/ui/tooltip";
import ProtectedRoute from "@/components/ProtectedRoute";
import GuestOnlyRoute from "@/components/GuestOnlyRoute";
import AppShell from "@/components/AppShell";
import ErrorBoundary from "@/components/ErrorBoundary";
import { Loader2 } from "lucide-react";
import { resolveLegacyCmsPath } from "@/middleware/authRedirects";

import Form from "@/pages/form";
import UserCmsLayout from "@/pages/usercms/layout";
import EditorCmsLayout from "@/pages/editorcms/layout";

const Index = lazy(() => import("./pages/Index"));
const CategoryPage = lazy(() => import("./pages/CategoryPage"));
const ArticlePage = lazy(() => import("./pages/ArticlePage"));
const MapPage = lazy(() => import("./pages/MapPage"));
const SubmitPage = lazy(() => import("./pages/SubmitPage"));
const MySubmissionsPage = lazy(() => import("./pages/MySubmissionsPage"));
const NotFound = lazy(() => import("./pages/NotFound"));
const Categories = lazy(() => import("./pages/Categories"));
const PortalSectionsPage = lazy(() => import("./pages/PortalSectionsPage"));
const InfoPage = lazy(() => import("./pages/info/InfoPage"));
const ClassifiedsPage = lazy(() => import("./pages/info/ClassifiedsPage"));
const BusinessDirectoryPage = lazy(() => import("./pages/info/BusinessDirectoryPage"));
const HighlightsPage = lazy(() => import("./pages/info/HighlightsPage"));
const MarketplaceAdsPage = lazy(() => import("./pages/marketplace/MarketplaceAdsPage"));
const MarketplaceAdFormPage = lazy(() => import("./pages/marketplace/MarketplaceAdFormPage"));
const MarketplaceAdDetailPage = lazy(() => import("./pages/marketplace/MarketplaceAdDetailPage"));
const MarketplaceMessagesPage = lazy(() => import("./pages/marketplace/MarketplaceMessagesPage"));
const MarketplaceFavoritesPage = lazy(() => import("./pages/marketplace/MarketplaceFavoritesPage"));

const queryClient = new QueryClient({
  defaultOptions: {
    queries: { retry: 1, staleTime: 30_000 },
  },
});

function PageLoader() {
  return (
    <div className="min-h-screen flex items-center justify-center bg-background">
      <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
    </div>
  );
}

function LegacyCmsRedirect() {
  const target = resolveLegacyCmsPath(window.location.pathname);
  return <Navigate to={target} replace />;
}

function AppRoutes() {
  return (
    <BrowserRouter>
      <AppShell>
        <Suspense fallback={<PageLoader />}>
          <Routes>
            <Route path="/" element={<Index />} />
            <Route path="/kategoria/:slug" element={<CategoryPage />} />
            <Route path="/categories" element={<Categories />} />
            <Route path="/sekcje" element={<PortalSectionsPage />} />
            <Route path="/artykuly/:slug" element={<ArticlePage />} />
            <Route path="/mapa" element={<MapPage />} />

            <Route path="/o-nas" element={<InfoPage pageKey="o-nas" />} />
            <Route path="/redakcja" element={<InfoPage pageKey="redakcja" />} />
            <Route path="/reklama" element={<InfoPage pageKey="reklama" />} />
            <Route path="/kontakt" element={<InfoPage pageKey="kontakt" />} />
            <Route
              path="/polityka-prywatnosci"
              element={<InfoPage pageKey="polityka-prywatnosci" />}
            />
            <Route path="/regulamin" element={<InfoPage pageKey="regulamin" />} />

            <Route path="/ads" element={<MarketplaceAdsPage />} />
            <Route
              path="/ads/new"
              element={
                <ProtectedRoute requireRole="user">
                  <MarketplaceAdFormPage />
                </ProtectedRoute>
              }
            />
            <Route path="/ads/:id" element={<MarketplaceAdDetailPage />} />
            <Route
              path="/messages"
              element={
                <ProtectedRoute requireRole="user">
                  <MarketplaceMessagesPage />
                </ProtectedRoute>
              }
            />
            <Route
              path="/favorites"
              element={
                <ProtectedRoute requireRole="user">
                  <MarketplaceFavoritesPage />
                </ProtectedRoute>
              }
            />
            <Route path="/ogloszenia" element={<MarketplaceAdsPage />} />
            <Route path="/ogloszenia/:action" element={<ClassifiedsPage />} />
            <Route path="/katalog-firm" element={<BusinessDirectoryPage />} />
            <Route path="/katalog-firm/:action" element={<BusinessDirectoryPage />} />
            <Route path="/wydarzenia" element={<HighlightsPage />} />

            <Route
              path="/login"
              element={
                <GuestOnlyRoute>
                  <Form />
                </GuestOnlyRoute>
              }
            />

            <Route
              path="/red"
              element={
                <GuestOnlyRoute>
                  <Form />
                </GuestOnlyRoute>
              }
            />

            <Route
              path="/user/*"
              element={
                <ProtectedRoute requireRole="user">
                  <UserCmsLayout />
                </ProtectedRoute>
              }
            />

            <Route
              path="/editor/*"
              element={
                <ProtectedRoute requireRole="editor">
                  <EditorCmsLayout />
                </ProtectedRoute>
              }
            />

            <Route path="/user/" element={<Navigate to="/user" replace />} />
            <Route path="/usercms/*" element={<LegacyCmsRedirect />} />
            <Route path="/usercms" element={<Navigate to="/user" replace />} />
            <Route path="/editorcms/*" element={<LegacyCmsRedirect />} />
            <Route path="/editorcms" element={<Navigate to="/editor" replace />} />

            <Route
              path="/zglos"
              element={
                <ProtectedRoute requireRole="user">
                  <SubmitPage />
                </ProtectedRoute>
              }
            />
            <Route
              path="/moje-zgloszenia"
              element={
                <ProtectedRoute requireRole="user">
                  <MySubmissionsPage />
                </ProtectedRoute>
              }
            />
            <Route path="/admin/*" element={<Navigate to="/editor" replace />} />

            <Route path="*" element={<NotFound />} />
          </Routes>
        </Suspense>
      </AppShell>
    </BrowserRouter>
  );
}

const App = () => {
  const tree = (
    <ErrorBoundary>
      <QueryClientProvider client={queryClient}>
        <AuthProvider>
          <TooltipProvider>
            <Toaster />
            <Sonner />
            <AppRoutes />
          </TooltipProvider>
        </AuthProvider>
      </QueryClientProvider>
    </ErrorBoundary>
  );

  if (!isAuth0Configured) return tree;

  return (
    <Auth0Provider
      domain={AUTH0_CONFIG.domain}
      clientId={AUTH0_CONFIG.clientId}
      authorizationParams={{
        redirect_uri: AUTH0_CONFIG.redirectUri,
        audience: AUTH0_CONFIG.audience,
      }}
      cacheLocation="localstorage"
    >
      {tree}
    </Auth0Provider>
  );
};

export default App;
