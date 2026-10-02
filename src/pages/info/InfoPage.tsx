import { Navigate } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import PublicPageLayout from "@/components/layout/PublicPageLayout";
import { InfoContent } from "@/components/info/InfoContent";
import { INFO_PAGES } from "@/content/footerPages";
import { fetchPublicSitePage } from "@/Api/service/sitePages.service";

type InfoPageKey = keyof typeof INFO_PAGES;

interface InfoPageProps {
  pageKey: InfoPageKey;
}

export default function InfoPage({ pageKey }: InfoPageProps) {
  const fallback = INFO_PAGES[pageKey];

  const { data: apiPage, isError } = useQuery({
    queryKey: ["site-page", pageKey],
    queryFn: () => fetchPublicSitePage(pageKey),
    retry: false,
  });

  if (!fallback && isError) {
    return <Navigate to="/strona-nie-istnieje" replace />;
  }

  const content = apiPage
    ? {
        title: apiPage.title,
        description: apiPage.description,
        sections: apiPage.sections as typeof fallback.sections,
      }
    : fallback;

  if (!content) {
    return <Navigate to="/strona-nie-istnieje" replace />;
  }

  return (
    <PublicPageLayout title={content.title} description={content.description}>
      <InfoContent content={content} />
    </PublicPageLayout>
  );
}
