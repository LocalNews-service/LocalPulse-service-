import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { Card, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { useAuth } from "@/contexts/AuthContext";
import {
  fetchCategories,
  fetchEditorPosts,
} from "@/Api/service/editor.service";
import CategoryFilter from "@/components/CategoryFilter";
import { getCategoryLabel, formatTimeAgo } from "@/data/mockData";

export default function EditorPostsPage() {
  const { getToken } = useAuth();
  const [category, setCategory] = useState("all");

  const { data: categories = [] } = useQuery({
    queryKey: ["categories"],
    queryFn: fetchCategories,
  });

  const { data: posts = [], isLoading } = useQuery({
    queryKey: ["editor-posts", category],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorPosts(token, category);
    },
  });

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
        <div>
          <h1 className="text-3xl font-black">Katalog postów</h1>
          <p className="text-muted-foreground">
            Filtruj opublikowane artykuły według kategorii i dodawaj wpisy widoczne na mapie.
          </p>
        </div>
        <Button asChild>
          <Link to="/editor/posts/new">Napisz nowy artykuł</Link>
        </Button>
      </div>

      <CategoryFilter
        categories={categories}
        selected={category}
        onSelect={setCategory}
      />

      {isLoading ? (
        <p>Ładowanie…</p>
      ) : posts.length === 0 ? (
        <p className="text-muted-foreground">Brak postów w tej kategorii.</p>
      ) : (
        <div className="space-y-3">
          {posts.map((post) => (
            <Card key={post.id} className="border-none shadow-sm">
              <CardContent className="p-4 flex flex-col md:flex-row md:items-center justify-between gap-3">
                <div>
                  <p className="font-semibold">{post.title}</p>
                  <p className="text-xs text-muted-foreground">
                    {getCategoryLabel(post.category)} ·{" "}
                    {formatTimeAgo(new Date(post.timestamp))}
                  </p>
                </div>
                <Button size="sm" variant="outline" asChild>
                  <Link to={`/artykuly/${post.slug}`} target="_blank">
                    Podgląd na stronie
                  </Link>
                </Button>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
