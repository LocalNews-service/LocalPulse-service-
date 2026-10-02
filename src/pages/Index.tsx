import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import Header from "@/components/Header";
import HeroSection from "@/components/HeroSection";
import IncidentCard from "@/components/IncidentCard";
import Footer from "@/components/footer";
import CategoryFilter from "@/components/CategoryFilter";
import SEOHead from "@/components/SEOHead";
import { incidents as mockIncidents } from "@/data/mockData";
import { fetchCategories, fetchPublicPosts } from "@/Api/service/editor.service";
import pl from "@/i18n/pl";

export default function Index() {
  const [category, setCategory] = useState("all");

  const { data: categories = [] } = useQuery({
    queryKey: ["categories"],
    queryFn: fetchCategories,
    retry: false,
  });

  const { data: posts = [], isError } = useQuery({
    queryKey: ["posts", category],
    queryFn: () => fetchPublicPosts({ category }),
    retry: false,
  });

  const list =
    !isError && posts.length > 0
      ? posts.map((p) => ({
          ...p,
          timestamp: new Date(p.timestamp),
        }))
      : mockIncidents;

  const filtered =
    category === "all"
      ? list
      : list.filter(
          (i) =>
            i.category === category ||
            (i as { categorySlug?: string }).categorySlug === category
        );

  return (
    <div className="min-h-screen bg-background">
      <SEOHead
        title={pl.nav.home}
        description={pl.index.metaDescription}
        type="website"
      />
      <Header />
      <HeroSection incidents={filtered} />

      <div className="container pb-12">
        <div className="max-w-4xl mx-auto space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-bold">{pl.index.latestIncidents}</h2>
            </div>
            <CategoryFilter
              categories={categories}
              selected={category}
              onSelect={setCategory}
            />
            <div className="space-y-3">
              {filtered.map((incident) => (
                <IncidentCard key={incident.id} incident={incident} />
              ))}
            </div>
        </div>
      </div>

      <Footer />
    </div>
  );
}
