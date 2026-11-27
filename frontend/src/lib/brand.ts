export const BRAND = {
  name: "Panorama Kraju",
  tagline: "Wiadomości, ogłoszenia i firmy z całej Polski",
  domain: "https://panoramakraju.pl",
  email: "kontakt@panoramakraju.pl",
  themeColor: "#0f2c74",
} as const;

export const CITY_LANDING = [
  "Warszawa",
  "Kraków",
  "Wrocław",
  "Poznań",
  "Gdańsk",
  "Szczecin",
  "Bydgoszcz",
  "Lublin",
  "Katowice",
  "Białystok",
  "Toruń",
  "Rzeszów",
  "Gdynia",
  "Częstochowa",
  "Radom",
  "Olsztyn",
] as const;

const DIACRITICS: Record<string, string> = {
  ą: "a", ć: "c", ę: "e", ł: "l", ń: "n", ó: "o", ś: "s", ź: "z", ż: "z",
};

export function citySlug(city: string): string {
  return city
    .toLowerCase()
    .replace(/[ąćęłńóśźż]/g, (letter) => DIACRITICS[letter] ?? letter)
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");
}

export function cityFromSlug(slug: string): string | undefined {
  return CITY_LANDING.find((city) => citySlug(city) === slug.toLowerCase());
}
