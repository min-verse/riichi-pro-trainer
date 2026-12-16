// The rules of one quiz run, with no React in it so they can be tested.
//
// Questions are asked one at a time. Each wrong answer is remembered. When the
// number of wrong answers since the last review reaches `limit`, the run stops
// asking new questions and forces a review pass: the learner must answer every
// missed question correctly before going on. Then the run continues.

export const REVIEW_LIMIT = 3;

export type Phase = "asking" | "review" | "summary";

export interface QuizSession {
  ids: string[]; // the planned questions, in order
  pos: number; // index in ids of the question being asked
  phase: Phase;
  answered: boolean; // the current question has been answered (right, in review)
  limit: number;
  missed: string[]; // wrong since the last review pass
  allMissed: string[]; // every question missed in this run (for the summary)
  review: string[]; // the review pass: questions to answer correctly
  reviewPos: number;
  reviewPasses: number;
  right: number; // first-time answers that were right (review answers are not counted)
  total: number;
}

export function startSession(ids: string[], limit = REVIEW_LIMIT): QuizSession {
  return {
    ids, pos: 0, phase: ids.length === 0 ? "summary" : "asking", answered: false, limit,
    missed: [], allMissed: [], review: [], reviewPos: 0, reviewPasses: 0, right: 0, total: 0,
  };
}

/** The question to show now, or null when the run is over. */
export function currentId(s: QuizSession): string | null {
  if (s.phase === "asking") return s.ids[s.pos] ?? null;
  if (s.phase === "review") return s.review[s.reviewPos] ?? null;
  return null;
}

/** Records an answer to the current question. */
export function answer(s: QuizSession, correct: boolean): QuizSession {
  const id = currentId(s);
  if (id === null) return s;
  if (s.phase === "review") {
    // A wrong try in review changes nothing: the learner tries again until right.
    return correct ? { ...s, answered: true } : s;
  }
  if (s.answered) return s; // one answer counts per question
  return {
    ...s, answered: true, total: s.total + 1, right: s.right + (correct ? 1 : 0),
    missed: correct ? s.missed : [...s.missed, id],
    allMissed: correct || s.allMissed.includes(id) ? s.allMissed : [...s.allMissed, id],
  };
}

/** Moves on after the current question was answered. Does nothing before that. */
export function advance(s: QuizSession): QuizSession {
  if (!s.answered || s.phase === "summary") return s;
  const next = { ...s, answered: false };
  if (s.phase === "review") {
    if (s.reviewPos + 1 < s.review.length) return { ...next, reviewPos: s.reviewPos + 1 };
    return afterQuestion({ ...next, phase: "asking", review: [], reviewPos: 0 });
  }
  if (s.missed.length >= s.limit) {
    return { ...next, phase: "review", review: s.missed, missed: [], reviewPos: 0, reviewPasses: s.reviewPasses + 1 };
  }
  return afterQuestion(next);
}

function afterQuestion(s: QuizSession): QuizSession {
  const pos = s.pos + 1;
  return pos >= s.ids.length ? { ...s, pos, phase: "summary" } : { ...s, pos };
}

/** How many wrong answers are left before the next forced review. */
export const untilReview = (s: QuizSession) => Math.max(0, s.limit - s.missed.length);

// ---------- choosing the questions ----------

export interface Pickable { id: string; topic: string }

/** Fisher-Yates shuffle with an injectable random source, so tests are repeatable. */
export function shuffle<T>(xs: readonly T[], rnd: () => number = Math.random): T[] {
  const a = [...xs];
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(rnd() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
}
