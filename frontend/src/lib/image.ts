export interface ImageSource {
  src: string;
  srcSet: string;
  width: number;
  height: number;
}

const CLOUDINARY = "res.cloudinary.com";
const WIDTHS = [320, 640, 960, 1280];

// ResponsiveImage describes where a picture comes from and how big it may be.
export interface ResponsiveImageOptions {
  alt: string;
  width?: number;
  height?: number;
  sizes?: string;
  eager?: boolean;
}

// imageSources builds the 1x/2x candidates for a picture. A hosted picture
// gets width variants; anything else is served as it is, with its dimensions
// in the attributes so the layout does not jump while it loads.
export function imageSources(url: string): { src: string; srcSet: string } {
  if (!url) return { src: "", srcSet: "" };

  if (url.includes(CLOUDINARY)) {
    const base = url.replace("/upload/", "/upload/f_auto,q_auto/");
    const candidates = WIDTHS.map((w) => {
      const variant = base.replace("/upload/", `/upload/w_${w}/`);
      return `${variant} ${w}w`;
    });
    return { src: base, srcSet: candidates.join(", ") };
  }

  return { src: url, srcSet: `${url} 1x, ${url} 2x` };
}

// defaultSizes matches the grid used by the card lists: one column on a phone,
// two on a tablet and three on a desktop.
export const CARD_SIZES = "(max-width: 640px) 100vw, (max-width: 1024px) 50vw, 33vw";

export const HERO_SIZES = "(max-width: 768px) 100vw, 66vw";
