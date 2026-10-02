import { useQuery } from "@tanstack/react-query";
import Header from "@/components/Header";
import SEOHead from "@/components/SEOHead";
import Footer from "@/components/footer";
import { fetchPortalBlocks } from "@/Api/service/portal.service";
import {
  PortalLeftNav,
  PortalRightWidgets,
} from "@/components/portal/PortalBlockRenderer";
import pl from "@/i18n/pl";

export default function PortalSectionsPage() {
  const { data: blocks = [] } = useQuery({
    queryKey: ["portal-blocks"],
    queryFn: fetchPortalBlocks,
  });

  const left = blocks.filter((b) => b.position === "left");
  const right = blocks.filter((b) => b.position === "right");

  return (
    <div className="min-h-screen bg-background flex flex-col">
      <SEOHead
        title={pl.portal.pageTitle}
        description={pl.portal.pageDescription}
        type="website"
      />
      <Header />

      <main className="container py-8 flex-1">
        <h1 className="text-2xl font-black mb-2">{pl.portal.pageTitle}</h1>
        <p className="text-muted-foreground text-sm mb-8">{pl.portal.pageDescription}</p>

        <div className="grid grid-cols-1 lg:grid-cols-12 gap-8">
          <div className="lg:col-span-3">
            <PortalLeftNav blocks={left} />
          </div>

          <div className="lg:col-span-6 space-y-6">
            <section className="rounded-xl border bg-card p-6">
              <h2 className="font-bold text-lg mb-4">{pl.portal.centerTitle}</h2>
              <p className="text-sm text-muted-foreground leading-relaxed">
                {pl.portal.centerBody}
              </p>
            </section>

            <section className="grid grid-cols-2 sm:grid-cols-3 gap-4">
              {right
                .filter((b) => b.type === "magazine_cover")
                .map((block) => (
                  <div key={block.id} className="col-span-1">
                    <a
                      href={block.href ?? "#"}
                      className="block rounded-lg overflow-hidden border hover:shadow-md transition"
                    >
                      {(block.payload as { imageUrl?: string })?.imageUrl ? (
                        <img
                          src={(block.payload as { imageUrl: string }).imageUrl}
                          alt={block.label}
                          className="w-full aspect-[3/4] object-cover"
                        />
                      ) : (
                        <div className="aspect-[3/4] bg-accent flex items-center justify-center text-xs font-semibold p-2 text-center text-accent-foreground">
                          {block.label}
                        </div>
                      )}
                    </a>
                  </div>
                ))}
            </section>
          </div>

          <div className="lg:col-span-3">
            <PortalRightWidgets
              blocks={right.filter((b) => b.type !== "magazine_cover")}
            />
          </div>
        </div>
      </main>

      <Footer />
    </div>
  );
}
