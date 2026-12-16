// Choosing which questions go into a quiz run.
import type { Progress } from "./progress";
import { isShaky, weakTopics } from "./stats";
import { shuffle, type Pickable } from "./quizSession";

export type QuizMode = "mixed" | "weak" | "marked" | "shaky" | "new";

export const MODE_LABELS: Record<QuizMode, string> = {
  mixed: "Mixed: random questions",
  weak: "Weak topics: where my accuracy is low",
  marked: "Marked for review",
  shaky: "Shaky: questions I last got wrong",
  new: "New: questions I have not answered yet",
};

/** The question banks, by topic prefix. */
export const AREAS: { prefix: string; label: string }[] = [
  { prefix: "train.t1", label: "Waits" },
  { prefix: "train.t4", label: "Match rules, honba, uma" },
  { prefix: "train.t5", label: "Game states and placement" },
  { prefix: "train.t6", label: "Exam topics: defense, push/fold, rules" },
];

export interface PickOptions {
  /** Topic prefixes to draw from (an empty list means every question). */
  prefixes: string[];
  mode: QuizMode;
  count: number;
}

const inAreas = (topic: string, prefixes: string[]) =>
  prefixes.length === 0 || prefixes.some((p) => topic === p || topic.startsWith(p + "."));

/** Question ids for a run, shuffled, at most `count`. May be fewer (or none) if few fit. */
export function pickQuestions(all: readonly Pickable[], p: Progress, o: PickOptions, rnd: () => number = Math.random): string[] {
  const pool = all.filter((q) => inAreas(q.topic, o.prefixes));
  let chosen: Pickable[];
  switch (o.mode) {
    case "weak": {
      const weak = new Set(weakTopics(p, 3, "train.").map((s) => s.topic));
      chosen = pool.filter((q) => weak.has(q.topic));
      break;
    }
    case "marked":
      chosen = pool.filter((q) => p.marked[q.id]);
      break;
    case "shaky":
      chosen = pool.filter((q) => isShaky(p.questions[q.id]));
      break;
    case "new":
      chosen = pool.filter((q) => !p.questions[q.id]);
      break;
    default:
      chosen = pool;
  }
  return shuffle(chosen, rnd).slice(0, o.count).map((q) => q.id);
}

/** How many questions each mode could draw from, for the set-up screen. */
export function availableCounts(all: readonly Pickable[], p: Progress, prefixes: string[]): Record<QuizMode, number> {
  const out = {} as Record<QuizMode, number>;
  for (const mode of Object.keys(MODE_LABELS) as QuizMode[]) out[mode] = pickQuestions(all, p, { prefixes, mode, count: Infinity }, () => 0).length;
  return out;
}
