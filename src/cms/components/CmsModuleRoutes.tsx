import { Suspense } from "react";
import { Route, Routes } from "react-router-dom";
import { Loader2 } from "lucide-react";
import type { CmsModuleDefinition } from "@/cms/types";

function ModuleLoader() {
  return (
    <div className="flex items-center justify-center py-20">
      <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
    </div>
  );
}

interface CmsModuleRoutesProps {
  modules: CmsModuleDefinition[];
}

export function CmsModuleRoutes({ modules }: CmsModuleRoutesProps) {
  return (
    <Routes>
      {modules.map((mod) => (
        <Route
          key={mod.id}
          path={mod.index ? undefined : mod.path}
          index={mod.index}
          element={
            <Suspense fallback={<ModuleLoader />}>
              <mod.Component />
            </Suspense>
          }
        />
      ))}
    </Routes>
  );
}
