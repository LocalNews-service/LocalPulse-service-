import { PlusCircle } from "lucide-react";
import CmsLayout from "@/components/Cms/CmsLayout";
import { CmsSidebar } from "@/cms/components/CmsSidebar";
import { CmsModuleRoutes } from "@/cms/components/CmsModuleRoutes";
import { userModules } from "@/cms/user/modules";
import { ChatBot } from "@/components/UserDashboard/ChatBot";
import pl from "@/i18n/pl";

export default function UserCmsLayout() {
  return (
    <CmsLayout
      sidebar={
        <CmsSidebar
          modules={userModules}
          basePath="/user"
          brand={{ title: "Biłgorajska", subtitle: "Panel", icon: PlusCircle }}
        />
      }
      panelLabel={pl.cms.panelLabel}
      extra={<ChatBot />}
    >
      <CmsModuleRoutes modules={userModules} />
    </CmsLayout>
  );
}
