import { Link } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { categories as fallbackCategories } from "@/data/mockData";

export interface CategoryOption {
  id: string;
  slug: string;
  label: string;
}

interface Props {
  selected: string;
  onSelect: (id: string) => void;
  categories?: CategoryOption[];
}

export default function CategoryFilter({
  selected,
  onSelect,
  categories = fallbackCategories.map((c) => ({ ...c, slug: c.id })),
}: Props) {
  return (
    <div className="flex gap-2 overflow-x-auto scrollbar-hide py-1">
      {categories.map((cat) => {
        const isAll = cat.id === "all";
        const active = selected === cat.id || selected === cat.slug;

        if (isAll) {
          return (
            <Button
              key={cat.id}
              variant={active ? "default" : "outline"}
              size="sm"
              className="shrink-0 text-xs"
              onClick={() => onSelect("all")}
              asChild
            >
              <Link to="/">{cat.label}</Link>
            </Button>
          );
        }

        return (
          <Button
            key={cat.id}
            variant={active ? "default" : "outline"}
            size="sm"
            className="shrink-0 text-xs"
            onClick={() => onSelect(cat.id)}
            asChild
          >
            <Link to={`/kategoria/${cat.slug}`}>{cat.label}</Link>
          </Button>
        );
      })}
    </div>
  );
}
