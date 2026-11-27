import { describe, expect, it } from "vitest";
import { excerpt, parseBlocks, readingTime } from "@/lib/article";

describe("article blocks", () => {
  it("splits plain text into paragraphs, headings and quotes", () => {
    const blocks = parseBlocks("Pierwszy akapit.\n\n## Śródtytuł\n\n> Cytat\n\nDrugi akapit.");
    expect(blocks.map((block) => block.type)).toEqual(["paragraph", "heading", "quote", "paragraph"]);
  });

  it("reads JSON blocks when the content is structured", () => {
    const blocks = parseBlocks('[{"type":"heading","text":"Wstęp"}]');
    expect(blocks).toHaveLength(1);
    expect(blocks[0]).toMatchObject({ type: "heading", text: "Wstęp" });
  });

  it("puts the lead image first", () => {
    const blocks = parseBlocks("Treść", "/foto.jpg");
    expect(blocks[0]).toMatchObject({ type: "image", src: "/foto.jpg" });
  });

  it("counts reading time from the words", () => {
    const words = Array.from({ length: 400 }, () => "słowo").join(" ");
    expect(readingTime(parseBlocks(words))).toBe(2);
  });

  it("builds an excerpt from paragraphs only", () => {
    const blocks = parseBlocks("## Tytuł\n\nKrótki tekst.");
    expect(excerpt(blocks)).toBe("Krótki tekst.");
  });
});
