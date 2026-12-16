// Pure helpers for the Train drills: grading answers and writing the
// step-by-step working. No React in here, so it is easy to test.
import type { GameStateDrill, HandDrill, Need, TableRow } from "./api";

/** Wind letters from the API to words. */
export const WIND_NAME: Record<string, string> = { E: "East", S: "South", W: "West", N: "North" };
export const SEAT_NAMES = ["East", "South", "West", "North"];

// ---------- payments ----------

/** "2000 all", "2,000ALL" and "2000" all mean the same dealer tsumo; "1300 / 2600" is "1300/2600". */
export function normalizePayment(s: string): string {
  return s.toLowerCase().replace(/[\s,]/g, "").replace(/all$/, "");
}

/** Does the typed payment match the answer (exam format: "3900", "2000 all", "1300/2600")? */
export function paymentMatches(input: string, answer: string): boolean {
  const a = normalizePayment(input);
  return a !== "" && a === normalizePayment(answer);
}

export const roundUp100 = (n: number) => Math.ceil(n / 100) * 100;

// ---------- waits ----------

const SUIT_ORDER = "mpsz";

/** Sort tile codes like "5m" into m, p, s, z order and by number. */
export function sortTiles(codes: string[]): string[] {
  return [...codes].sort((a, b) => SUIT_ORDER.indexOf(a[1]) - SUIT_ORDER.indexOf(b[1]) || Number(a[0]) - Number(b[0]));
}

export function sameTileSet(picked: Iterable<string>, waits: string[]): boolean {
  const a = new Set(picked);
  return a.size === waits.length && waits.every((w) => a.has(w));
}

/** The exam's chinitsu answer format: ascending digits of the waiting tiles, e.g. "2356". */
export function waitDigits(waits: string[]): string {
  return sortTiles(waits).map((w) => w[0]).join("");
}

export interface WaitFeedback {
  correct: boolean;
  missed: string[];
  wrong: string[];
}

export function gradeWaits(picked: Iterable<string>, waits: string[]): WaitFeedback {
  const p = new Set(picked);
  return {
    correct: sameTileSet(p, waits),
    missed: sortTiles(waits.filter((w) => !p.has(w))),
    wrong: sortTiles([...p].filter((x) => !waits.includes(x))),
  };
}

// ---------- scoring ----------

export interface ScoringAnswer {
  yaku: string[]; // chosen yaku and yakuman names
  han: number | null;
  fu: number | null; // null when the hand is a limit hand
  payment: string;
}

export interface ScoringGrade {
  yaku: { ok: boolean; missed: string[]; extra: string[] };
  han: boolean;
  fu: boolean;
  payment: boolean;
  all: boolean;
}

/** Yakuman and 5+ han hands have no fu to give: han and fu are not asked. */
export function isLimitHand(d: HandDrill): boolean {
  return d.key.yakuman.length > 0 || d.key.han >= 5;
}

export function gradeScoring(d: HandDrill, a: ScoringAnswer): ScoringGrade {
  const want = d.key.yakuman.length > 0 ? d.key.yakuman : d.key.yaku.map((y) => y.name);
  const have = new Set(a.yaku);
  const missed = want.filter((w) => !have.has(w));
  const extra = [...have].filter((h) => !want.includes(h));
  const limit = isLimitHand(d);
  const yaku = { ok: missed.length === 0 && extra.length === 0, missed, extra };
  const han = d.key.yakuman.length > 0 || a.han === d.key.han;
  // Seven pairs is 25 fu and thirteen orphans has none; limit hands need no fu.
  const fu = limit || a.fu === d.key.fu;
  const payment = paymentMatches(a.payment, d.key.pay);
  return { yaku, han, fu, payment, all: yaku.ok && han && fu && payment };
}

const LIMIT_BASE: Record<string, number> = { mangan: 2000, haneman: 3000, baiman: 4000, sanbaiman: 6000, yonbaiman: 8000, yakuman: 8000 };

export interface Step { title: string; lines: string[] }

/** The working for a scored hand, in the order a player would do it. */
export function scoreSteps(d: HandDrill): Step[] {
  const k = d.key;
  const steps: Step[] = [];
  const dealer = d.seat_wind === "E";
  steps.push({
    title: "1. Read the hand",
    lines: [
      `Reading: ${k.reading}.`,
      `The winning tile ${d.win_tile} completes a ${k.wait} wait.`,
      `You are ${WIND_NAME[d.seat_wind]} (${dealer ? "the dealer" : "not the dealer"}); the round wind is ${WIND_NAME[d.round_wind]}. You win by ${d.tsumo ? "tsumo" : "ron"}.`,
    ],
  });

  if (k.yakuman.length > 0) {
    steps.push({ title: "2. Yaku", lines: [`Yakuman: ${k.yakuman.join(", ")}. A yakuman ignores other yaku and dora.`] });
  } else {
    const lines = k.yaku.map((y) => `${y.name}: ${y.han} han`);
    lines.push(k.dora ? `dora: ${k.dora} han (the indicators ${d.dora_indicators} point to ${k.dora_tiles.join(", ")})` : `dora: 0 (the indicators ${d.dora_indicators} point to ${k.dora_tiles.join(", ")}, none in your hand)`);
    if (d.riichi || d.double_riichi) lines.push(`ura dora: ${k.ura} han${k.ura_tiles.length ? ` (indicators point to ${k.ura_tiles.join(", ")})` : ""}`);
    lines.push(`Total: ${k.han} han.`);
    steps.push({ title: "2. Han", lines });
  }

  if (isLimitHand(d)) {
    steps.push({ title: "3. Fu", lines: ["Not needed: a hand of 5 or more han, or a yakuman, is a limit hand and fu does not change its value."] });
  } else {
    const raw = k.fu_items.reduce((s, i) => s + i.fu, 0);
    const lines = k.fu_items.map((i) => `${i.fu >= 0 ? "+" : ""}${i.fu} ${i.name}`);
    lines.push(raw === k.fu ? `Total: ${k.fu} fu.` : `Total: ${raw} fu, rounded up to ${k.fu} fu.`);
    steps.push({ title: "3. Fu", lines });
  }

  const baseLines: string[] = [];
  if (k.yakuman.length > 0) {
    baseLines.push(`${k.yakuman.length === 1 ? "A yakuman" : `${k.yakuman.length} yakuman`}: ${k.base.toLocaleString()} base points.`);
  } else if (k.limit) {
    baseLines.push(`${k.han} han is a ${k.limit} here: ${(LIMIT_BASE[k.limit] ?? k.base).toLocaleString()} base points.`);
  } else {
    const raw = k.fu * 2 ** (k.han + 2);
    baseLines.push(`fu × 2^(han + 2) = ${k.fu} × ${2 ** (k.han + 2)} = ${raw.toLocaleString()}.`);
    if (raw !== k.base) baseLines.push(`WRC rounds this up to a mangan: ${k.base.toLocaleString()} base points (kiriage).`);
  }
  steps.push({ title: "4. Base points", lines: baseLines });

  const b = k.base;
  const pay: string[] = [];
  if (!d.tsumo) {
    const m = dealer ? 6 : 4;
    pay.push(`Ron by ${dealer ? "the dealer" : "a non-dealer"}: base × ${m} = ${(b * m).toLocaleString()}, rounded up to ${roundUp100(b * m).toLocaleString()}. The discarder pays it.`);
  } else if (dealer) {
    pay.push(`Dealer tsumo: each opponent pays base × 2 = ${(b * 2).toLocaleString()}, rounded up to ${roundUp100(b * 2).toLocaleString()}.`);
  } else {
    pay.push(`Non-dealer tsumo: the dealer pays base × 2 = ${roundUp100(b * 2).toLocaleString()} and each other player pays base × 1 = ${roundUp100(b).toLocaleString()}.`);
  }
  pay.push(`Answer in exam format: ${k.pay}.`);
  if (d.honba || d.riichi_sticks) {
    pay.push(`With ${d.honba} honba and ${d.riichi_sticks} riichi sticks the winner collects ${k.total.toLocaleString()} in total (honba add 300 each by ron, 100 from each payer by tsumo; each stick is 1,000).`);
  }
  steps.push({ title: "5. Payment", lines: pay });
  return steps;
}

// ---------- scoring table drill ----------

export function tableCell(row: TableRow, dealer: boolean, tsumo: boolean): string {
  return dealer ? (tsumo ? row.dealer_tsumo : row.dealer_ron) : tsumo ? row.non_dealer_tsumo : row.non_dealer_ron;
}

export function handLabel(row: { han: number; fu: number; limit: string }): string {
  if (row.fu === 0) return `${row.han} han (${row.limit})`;
  return row.limit ? `${row.han} han ${row.fu} fu (${row.limit})` : `${row.han} han ${row.fu} fu`;
}

// ---------- game-state drill ----------

export function seatName(d: GameStateDrill, p: number): string {
  return SEAT_NAMES[(p - d.dealer + 4) % 4];
}

export function wayName(d: GameStateDrill, n: Need): string {
  return n.way === "tsumo" ? "Tsumo" : `Ron off ${seatName(d, n.ron_from!)}`;
}

export const placeWord = (n: number) => ["", "1st", "2nd", "3rd", "4th"][n];

export function goalText(d: GameStateDrill): string {
  if (d.goal.kind === "minimize_uma_loss") return "Lose as little uma as possible: take the best uma and oka any single win can give you.";
  let t = d.goal.placement === 1 ? "Finish 1st" : `Finish ${placeWord(d.goal.placement!)} or better`;
  t += d.goal.ties_count ? "; a tie for that place counts" : "; a tie does not count";
  if (d.goal.max_fu > 0) t += `; the hand has at most ${d.goal.max_fu} fu`;
  return t + ".";
}

export interface StateGrade {
  way: string;
  ok: boolean;
  /** The chosen hand is worth the same as the answer but written with other han and fu. */
  sameValue: boolean;
}

/**
 * Grades one way of winning. `choice` is the chosen table row (or "none" for
 * "cannot reach the goal"). A different han/fu with the same base points is
 * right: the solver's answer is the smallest payment, not a particular han/fu.
 */
export function gradeState(need: Need, choice: Pick<TableRow, "han" | "fu" | "base"> | "none" | null): { ok: boolean; sameValue: boolean } {
  if (choice === null) return { ok: false, sameValue: false };
  if (choice === "none") return { ok: !need.reachable, sameValue: false };
  if (!need.reachable) return { ok: false, sameValue: false };
  const ok = choice.base === need.base;
  return { ok, sameValue: ok && !(choice.han === need.han && choice.fu === (need.fu ?? 0)) };
}

/** Rows a player may choose for this way: only han/fu that can occur by tsumo or by ron for this seat. */
export function rowsFor(rows: TableRow[], heroIsDealer: boolean, tsumo: boolean): TableRow[] {
  return rows.filter((r) => tableCell(r, heroIsDealer, tsumo) !== "");
}
