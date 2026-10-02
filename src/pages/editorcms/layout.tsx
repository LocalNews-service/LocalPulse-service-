import { useQuery } from "@tanstack/react-query";
import { FileText } from "lucide-react";
import CmsLayout from "@/components/Cms/CmsLayout";
import { CmsSidebar } from "@/cms/components/CmsSidebar";
import { CmsModuleRoutes } from "@/cms/components/CmsModuleRoutes";
import { editorModules } from "@/cms/editor/modules";
import { useAuth } from "@/contexts/AuthContext";
import { fetchEditorOverview } from "@/Api/service/editor.service";

export default function EditorCmsLayout() {
  const { getToken } = useAuth();

  const { data: overview } = useQuery({
    queryKey: ["editor-overview"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorOverview(token);
    },
    refetchInterval: 60_000,
  });

  const badges = {
    pending: overview?.pending ?? 0,
    classifiedsPending: overview?.classifiedsPending ?? 0,
    businessPending: overview?.businessPending ?? 0,
  };

  return (
    <CmsLayout
      sidebar={
        <CmsSidebar
          modules={editorModules}
          basePath="/editor"
          brand={{ title: "Biłgorajska", subtitle: "Redakcja", icon: FileText }}
          badges={badges}
          logoutRedirect="/login?editor=1"
        />
      }
      panelLabel="Panel redaktora"
      welcomeTitle="Panel redakcji"
    >
      <CmsModuleRoutes modules={editorModules} />
    </CmsLayout>
  );
}
