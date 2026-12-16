// Turning saved answers into per-topic accuracy, and finding weak topics.
import type { Progress, QuestionRecord } from "./progress";

/** A topic is weak after at least this many attempts with accuracy below WEAK_BELOW. */
export const WEAK_MIN_ATTEMPTS = 3;
export const WEAK_BELOW = 0.7;

export interface TopicStat {
  topic: string; // e.g. "train.t4.honba"
  attempts: number;
  right: number;
  questions: number; // different questions tried
  accuracy: number; // right / attempts, 0 when there are no attempts
}

/** Readable names for the Train topics (the part after the area, e.g. "train.t4.honba"). */
export const TOPIC_LABELS: Record<string, string> = {
  "train.t1": "Waits",
  "train.t1.simple": "Waits: simple",
  "train.t1.complex": "Waits: complex",
  "train.t1.chinitsu": "Waits: chinitsu",
  "train.t4": "Match rules",
  "train.t4.honba": "Match rules: honba",
  "train.t4.renchan": "Match rules: renchan",
  "train.t4.seat-selection": "Match rules: seat selection",
  "train.t4.uma": "Match rules: uma and ties",
  "train.t4.oka": "Match rules: oka",
  "train.t4.floating-uma": "Match rules: floating uma",
  "train.t4.game-length": "Match rules: game length",
  "train.t4.tie-break": "Match rules: tie-breaks",
  "train.t5": "Game states and placement",
  "train.t5.min-hand": "Placement: smallest hand",
  "train.t5.target": "Placement: best way to win",
  "train.t5.uma": "Placement: uma change",
  "train.t6": "Exam topics",
  "train.t6.rules": "Exam: rules",
  "train.t6.defense": "Exam: defense",
  "train.t6.push-fold": "Exam: push or fold",
  "learn.1": "Lessons: tiles and suits",
  "learn.2": "Lessons: sets and hands",
  "learn.3": "Lessons: the wall and discards",
  "learn.4": "Lessons: complete and valid hands",
  "learn.5": "Lessons: riichi, calls, and winning",
  "learn.6": "Lessons: waits, yaku, and scoring",
  "learn.7": "Lessons: the match",
  "learn.8": "Lessons: scoring a game",
};

export const topicLabel = (t: string) => TOPIC_LABELS[t] ?? t;

/** Cuts a topic to its first `depth` dot-separated parts: ("train.t4.honba", 2) -> "train.t4". */
export const topicAt = (topic: string, depth: number) => topic.split(".").slice(0, depth).join(".");

/**
 * Accuracy per topic. `depth` groups topics: 3 keeps "train.t4.honba", 2 groups
 * it into "train.t4". Records saved without a topic are skipped.
 */
export function topicStats(p: Progress, depth = 3, prefix = ""): TopicStat[] {
  const by = new Map<string, TopicStat>();
  for (const rec of Object.values(p.questions)) {
    if (!rec.topic || !rec.topic.startsWith(prefix)) continue;
    const t = topicAt(rec.topic, depth);
    const s = by.get(t) ?? { topic: t, attempts: 0, right: 0, questions: 0, accuracy: 0 };
    s.attempts += rec.attempts;
    s.right += rec.right;
    s.questions += 1;
    by.set(t, s);
  }
  for (const s of by.values()) s.accuracy = s.attempts ? s.right / s.attempts : 0;
  return [...by.values()].sort((a, b) => a.topic.localeCompare(b.topic));
}

export const isWeak = (s: TopicStat) => s.attempts >= WEAK_MIN_ATTEMPTS && s.accuracy < WEAK_BELOW;

/** Weak topics, the weakest first. */
export function weakTopics(p: Progress, depth = 3, prefix = "train."): TopicStat[] {
  return topicStats(p, depth, prefix).filter(isWeak).sort((a, b) => a.accuracy - b.accuracy || b.attempts - a.attempts);
}

/** A question the learner is still shaky on: the last try was wrong, or it is mostly wrong. */
export const isShaky = (r: QuestionRecord | undefined) => !!r && (!r.lastCorrect || (r.attempts >= 2 && r.right / r.attempts < 0.5));
