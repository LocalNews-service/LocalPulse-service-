export interface LiveFeedItem {
  id: string;
  text: string;
  time: string;
  isNew: boolean;
}

export const liveFeedItems: LiveFeedItem[] = [
  { id: "lf1", text: "Policja informuje o ruchu wahadłowym na DK74 pod Frampolem", time: "2 min temu", isNew: true },
  { id: "lf2", text: "Strażacy zakończyli lokalizację pożaru budynku gospodarczego w Tarnogrodzie", time: "6 min temu", isNew: true },
  { id: "lf3", text: "Trwa usuwanie rozbitych pojazdów z jezdni po wypadku pod Frampolem", time: "11 min temu", isNew: false },
  { id: "lf4", text: "Biłgorajska policja potwierdza zatrzymanie kierowcy po pościgu w rejonie ul. Krzeszowskiej", time: "17 min temu", isNew: false },
  { id: "lf5", text: "IMGW podtrzymuje ostrzeżenie burzowe dla całego powiatu biłgorajskiego", time: "23 min temu", isNew: false },
  { id: "lf6", text: "W centrum Biłgoraja trwają prace przy usuwaniu awarii wodociągu", time: "31 min temu", isNew: false },
  { id: "lf7", text: "Policja zabezpiecza monitoring po nocnym włamaniu do sklepu w Józefowie", time: "39 min temu", isNew: false },
  { id: "lf8", text: "Służby apelują o ostrożność na drogach powiatu z uwagi na możliwe opady i silny wiatr", time: "46 min temu", isNew: false },
];
