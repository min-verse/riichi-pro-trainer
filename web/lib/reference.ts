/**
 * The cheat sheets on /reference. All four are by axellegeyre.com / zessx, published under CC BY-SA 4.0
 * (the license is printed on each sheet's credits strip and checked 2026-12-15). They are shown unmodified.
 * If you edit an image, the edited version must also be shared under CC BY-SA 4.0 (see docs/ASSETS.md).
 */
export type Sheet = {
  id: string;
  title: string;
  use: string; // one line: when to reach for it
  file: string; // under web/public/reference/
  width: number;
  height: number;
  version: string; // as printed on the sheet
  alt: string;
};

export const SOURCE_URL = "https://zes.sx/riichi";
export const LICENSE = { name: "CC BY-SA 4.0", url: "https://creativecommons.org/licenses/by-sa/4.0/" };

export const SHEETS: Sheet[] = [
  {
    id: "score",
    title: "Scoring table",
    use: "Han, fu, and points for dealer and non-dealer, ron and tsumo, plus honba and tenpai payments.",
    file: "score-v2.1-en.jpg", width: 3368, height: 2380, version: "v2.1-en (2026-08)",
    alt: "A one-page scoring sheet in three parts. Part 1 lists every yaku with its han value for a concealed hand and for an open hand, and how dora indicators work. Part 2 lists fu: 25 for seven pairs, 20 base, bonuses for melds, ron, tsumo, waits, and pairs, with the total rounded up to the nearest ten, followed by honba and tenpai payment rules. Part 3 is the points table, with rows for 1 to 4 han by fu value and the limit hands mangan to yakuman, for dealer and non-dealer, ron and tsumo.",
  },
  {
    id: "yaku",
    title: "Yaku with example hands",
    use: "Every yaku with its han, split by sequences, terminals and honors, triplets, suits, and others, with an example hand for each.",
    file: "yakus-v2.2-en.jpg", width: 3368, height: 2380, version: "v2.2-en (2026-08)",
    alt: "A one-page yaku sheet in columns: yaku based on sequences, on terminals and honors, on pairs, triplets, and quads, on suits, and other yaku. Each yaku has its Japanese name, English name, han value for a concealed and an open hand, a short description, and an example hand drawn with tiles. Yakuman are marked, and the common yaku are tagged. A strip at the bottom explains dora and uradora.",
  },
  {
    id: "start",
    title: "Beginner sheet",
    use: "Tiles, sets, how to win, dora, riichi, furiten, and a few easy yaku, in simplified form.",
    file: "initiation-v2.1-en.jpg", width: 3368, height: 2380, version: "v2.1-en (2026-08)",
    alt: "A one-page beginner sheet. It shows the suits and honors, the round wind and seat wind, and the four basic elements: sequence, triplet, quad, and pair. Then how to win by tsumo or ron with four sets and a pair, how dora and the dead wall work, how riichi is declared, the three kinds of furiten, and a short list of simple yaku with example hands.",
  },
  {
    id: "ruler",
    title: "Quick-reference strip",
    use: "A thin strip to keep beside the table: tiles, calls, and turn order.",
    file: "ruler-v2.0-en.jpg", width: 3368, height: 520, version: "v2.0-en (2026-08)",
    alt: "A narrow strip showing the tiles of each suit and the honors with their names, then the calls: chii on the player to your left, pon and kan on any player, ron on any player's discard, tsumo on your own draw, and arrows for the order of players and direction of the draw.",
  },
];
