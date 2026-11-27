export type ArticleBlock =
  | { type: "paragraph"; text: string }
  | { type: "heading"; text: string; level?: 2 | 3 }
  | { type: "image"; src: string; alt: string; caption?: string }
  | { type: "gallery"; images: { src: string; alt: string; caption?: string }[] }
  | { type: "quote"; text: string; author?: string }
  | { type: "video"; src: string; title: string; poster?: string }
  | { type: "box"; title: string; text: string };

const HEADING_PATTERN = /^#{2,3}\s+(.*)$/;
const QUOTE_PATTERN = /^>\s+(.*)$/;
const BOX_PATTERN = /^(?:Ramka|RAMKA):\s*(.*)$/;

export function readingTime(blocks: ArticleBlock[]): number {
  const words = blocks
    .map((block) => {
      switch (block.type) {
        case "paragraph":
        case "heading":
        case "quote":
          return block.text;
        case "box":
          return `${block.title} ${block.text}`;
        default:
          return "";
      }
    })
    .join(" ")
    .split(/\s+/)
    .filter(Boolean).length;

  return Math.max(1, Math.round(words / 200));
}

export function parseBlocks(content: string, imageUrl?: string): ArticleBlock[] {
  const source = content.trim();
  if (source.startsWith("[")) {
    try {
      const parsed = JSON.parse(source) as ArticleBlock[];
      if (Array.isArray(parsed) && parsed.length > 0) return parsed;
    } catch {
      return fallbackBlocks(source, imageUrl);
    }
  }
  return fallbackBlocks(source, imageUrl);
}

function fallbackBlocks(content: string, imageUrl?: string): ArticleBlock[] {
  const blocks: ArticleBlock[] = [];
  if (imageUrl) blocks.push({ type: "image", src: imageUrl, alt: "", caption: "" });

  let paragraph: string[] = [];
  const flush = () => {
    const text = paragraph.join(" ").trim();
    if (text) blocks.push({ type: "paragraph", text });
    paragraph = [];
  };

  for (const rawLine of content.split(/\r?\n/)) {
    const line = rawLine.trim();
    if (!line) {
      flush();
      continue;
    }
    const heading = line.match(HEADING_PATTERN);
    if (heading) {
      flush();
      blocks.push({ type: "heading", text: heading[1], level: line.startsWith("###") ? 3 : 2 });
      continue;
    }
    const quote = line.match(QUOTE_PATTERN);
    if (quote) {
      flush();
      blocks.push({ type: "quote", text: quote[1] });
      continue;
    }
    const box = line.match(BOX_PATTERN);
    if (box) {
      flush();
      const [title, ...rest] = box[1].split("|");
      blocks.push({ type: "box", title: title.trim(), text: rest.join("|").trim() });
      continue;
    }
    paragraph.push(line);
  }
  flush();

  return blocks;
}

export function excerpt(blocks: ArticleBlock[], limit = 220): string {
  const text = blocks
    .filter((block) => block.type === "paragraph")
    .map((block) => (block.type === "paragraph" ? block.text : ""))
    .join(" ");
  return text.length > limit ? `${text.slice(0, limit).trimEnd()}…` : text;
}
