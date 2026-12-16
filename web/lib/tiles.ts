// Tile notation helpers. Compact strings such as "123m456p789s1122z" match
// the Go engine's notation (api/engine/parse.go): m = characters, p = circles,
// s = bamboo, z = honors 1-7 (East, South, West, North, White, Green, Red).
// "0" means a red five (WRC has none, but the content schema allows it).

export type Suit = "m" | "p" | "s" | "z";

export interface TileId {
  suit: Suit;
  num: number; // 1-9 (z: 1-7)
  red?: boolean; // red five
}

const SUIT_NAME: Record<Suit, string> = { m: "characters", p: "circles", s: "bamboo", z: "honors" };
const HONOR_NAME = ["East wind", "South wind", "West wind", "North wind", "White dragon", "Green dragon", "Red dragon"];

/** Parse "123m456p0s1z" into tiles in order. Throws on anything malformed. */
export function parseTiles(s: string): TileId[] {
  const out: TileId[] = [];
  let pending: number[] = [];
  for (const ch of s.replace(/\s+/g, "")) {
    if (ch >= "0" && ch <= "9") {
      pending.push(Number(ch));
    } else if (ch === "m" || ch === "p" || ch === "s" || ch === "z") {
      if (pending.length === 0) throw new Error(`suit "${ch}" has no digits in "${s}"`);
      for (const d of pending) {
        const red = d === 0;
        const num = red ? 5 : d;
        if (ch === "z" ? num < 1 || num > 7 || red : num < 1) throw new Error(`bad tile ${d}${ch} in "${s}"`);
        out.push(red ? { suit: ch, num, red } : { suit: ch, num });
      }
      pending = [];
    } else {
      throw new Error(`unexpected "${ch}" in "${s}"`);
    }
  }
  if (pending.length > 0) throw new Error(`digits without a suit at the end of "${s}"`);
  return out;
}

/** "3p", or "0m" for a red five. */
export function tileCode(t: TileId): string {
  return `${t.red ? 0 : t.num}${t.suit}`;
}

/** Screen-reader name, e.g. "3 of bamboo" or "East wind". Same wording as the Go engine. */
export function tileName(t: TileId): string {
  if (t.suit === "z") return HONOR_NAME[t.num - 1];
  return `${t.red ? "red " : ""}${t.num} of ${SUIT_NAME[t.suit]}`;
}

const HONOR_JP = ["ton", "nan", "shaa", "pei", "haku", "hatsu", "chun"];

/** Name for on-screen text: "ton (East wind)" for honors, "5p (5 of circles)" otherwise. */
export function tileLabel(code: string): string {
  const [t] = parseTiles(code);
  return t.suit === "z" ? `${HONOR_JP[t.num - 1]} (${tileName(t)})` : `${code} (${tileName(t)})`;
}

export type MeldType = "chi" | "pon" | "minkan" | "ankan" | "shouminkan";
export type CalledFrom = "left" | "across" | "right";

export interface MeldData {
  type: MeldType;
  tiles: string;
  called_from?: CalledFrom;
}

/** Removes one copy of `tile` ("3p") from a compact hand string. */
export function removeOne(hand: string, tile: string): string {
  const suit = tile[tile.length - 1];
  const out: string[] = [];
  let digits = "";
  let removed = false;
  for (const ch of hand) {
    if (ch >= "0" && ch <= "9") { digits += ch; continue; }
    if (ch === suit && !removed && digits.includes(tile[0])) {
      digits = digits.replace(tile[0], "");
      removed = true;
    }
    if (digits) out.push(digits + ch);
    digits = "";
  }
  return out.join("");
}

