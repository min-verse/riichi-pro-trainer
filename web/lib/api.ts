// Types and fetch helpers for the Go API (api/server). The browser calls
// /api/..., which next.config.ts forwards to the Go service.
import type { MeldData } from "./tiles";

export interface HandDrill {
  seed: number;
  concealed: string; // includes the winning tile
  melds: MeldData[];
  win_tile: string;
  tsumo: boolean;
  seat_wind: string; // E S W N
  round_wind: string;
  riichi: boolean;
  double_riichi: boolean;
  ippatsu: boolean;
  haitei: boolean;
  houtei: boolean;
  rinshan: boolean;
  chankan: boolean;
  dora_indicators: string;
  ura_indicators?: string;
  honba: number;
  riichi_sticks: number;
  key: {
    yaku: { name: string; han: number }[];
    yakuman: string[];
    dora: number;
    ura: number;
    han: number;
    fu: number;
    base: number;
    limit: string;
    wait: string;
    pay: string; // exam format
    total: number;
    fu_items: { name: string; fu: number }[];
    reading: string;
    dora_tiles: string[];
    ura_tiles: string[];
  };
}

export interface Need {
  way: "tsumo" | "ron";
  ron_from?: number;
  reachable: boolean;
  han?: number;
  fu?: number;
  hand?: string;
  pay?: string;
  placement_after?: number;
  scores_after?: [number, number, number, number];
  base?: number;
  improves?: boolean;
  hanchan_after?: number;
  uma_delta: number;
}

export interface GameStateDrill {
  seed: number;
  round_wind: string;
  hand_number: number;
  dealer: number;
  scores: [number, number, number, number];
  honba: number;
  riichi_sticks: number;
  hero: number;
  goal: { kind: "placement" | "minimize_uma_loss"; placement?: number; ties_count: boolean; max_fu: number };
  uma: [number, number, number, number];
  starting_points: number;
  return_points: number;
  oka: number;
  final_by_time_limit: boolean;
  now: { placement: number; hanchan: number };
  needs: Need[];
}

export interface Health { status: string; lessons: number; questions: number; glossary_terms: number }

async function getJSON<T>(url: string): Promise<T> {
  const res = await fetch(url, { cache: "no-store" });
  if (!res.ok) throw new Error(`${url}: ${res.status}`);
  return res.json() as Promise<T>;
}

export const fetchHandDrill = () => getJSON<HandDrill>("/api/drills/hand");
export const fetchGameStateDrill = (exam: boolean) => getJSON<GameStateDrill>(`/api/drills/game-state${exam ? "?exam=1" : ""}`);

// ---- content (lessons and questions) ----

export interface Source { kind: string; citation: string; url?: string }

export interface LessonSummary {
  id: string;
  topic: string;
  title: string;
  order: number;
  unlocks_after: string | null;
  needs_review: boolean;
}

export type LessonStep =
  | { type: "text"; markdown: string }
  | { type: "tiles"; hand?: string; melds?: import("./tiles").MeldData[]; discards?: string; highlight?: string; interactive?: boolean; caption: string }
  | { type: "check"; question_id: string };

export interface Lesson extends LessonSummary {
  source: Source;
  introduces_terms: string[] | null;
  steps: LessonStep[];
}

export interface Choice { id: string; text: string; tiles?: string }

export interface Question {
  id: string;
  topic: string;
  source: Source;
  needs_review: boolean;
  prompt: string;
  prompt_tiles?: string;
  choices: Choice[];
  correct: string;
  explanation: string;
  difficulty: string;
  tags: string[] | null;
  glossary_refs: string[] | null;
}

// ---- Train drills ----

export type WaitKind = "simple" | "complex" | "chinitsu";

export interface WaitDrill {
  seed: number;
  kind: WaitKind;
  hand: string; // 13 tiles
  waits: string[]; // ascending, e.g. ["2m", "5m"]
  four_copy: string[]; // fit the shape, but all four are in the hand
}

export interface TableRow {
  han: number;
  fu: number; // 0 for 5+ han
  limit: string;
  base: number;
  non_dealer_ron: string; // "" when this han/fu cannot happen that way
  non_dealer_tsumo: string;
  dealer_ron: string;
  dealer_tsumo: string;
}

export interface TableDrill {
  seed: number;
  han: number;
  fu: number;
  limit: string;
  dealer: boolean;
  tsumo: boolean;
  answer: string;
  base: number;
}

export interface YakuLists { yaku: string[]; yakuman: string[] }

export const fetchWaitDrill = (kind: WaitKind) => getJSON<WaitDrill>(`/api/drills/waits?kind=${kind}`);
export const fetchTableDrill = () => getJSON<TableDrill>("/api/drills/table");
export const fetchScoringTable = () => getJSON<TableRow[]>("/api/scoring-table");
export const fetchYaku = () => getJSON<YakuLists>("/api/yaku");

export interface GlossaryTerm {
  id: string;
  topic: string;
  source: Source;
  needs_review: boolean;
  term: string;
  native?: string;
  aliases?: string[] | null;
  definition: string;
  example_tiles?: string;
  see_also?: string[] | null;
}
