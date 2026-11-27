export function similarTitles(left: string, right: string): number {
  const toWords = (value: string): Set<string> =>
    new Set(
      value
        .toLowerCase()
        .replace(/[^\p{L}\p{N}\s]+/gu, " ")
        .split(/\s+/)
        .filter((word) => word.length >= 3),
    );

  const a = toWords(left);
  const b = toWords(right);
  if (a.size === 0 || b.size === 0) return 0;

  let shared = 0;
  for (const word of a) {
    if (b.has(word)) shared += 1;
  }
  const union = a.size + b.size - shared;
  return union === 0 ? 0 : Math.round((shared / union) * 1000) / 1000;
}

export const DESK_DUPLICATE_THRESHOLD = 0.9;
