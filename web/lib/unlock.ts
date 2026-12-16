// Which lessons a learner may open. A lesson unlocks when the lesson named in
// its `unlocks_after` is complete (the first lesson has none).
import type { LessonSummary } from "./api";
import type { Progress } from "./progress";

export type LessonStatus = "complete" | "available" | "locked";

export function lessonStatus(lesson: LessonSummary, progress: Progress): LessonStatus {
  if (progress.lessons[lesson.id]) return "complete";
  if (lesson.unlocks_after === null || progress.lessons[lesson.unlocks_after]) return "available";
  return "locked";
}

export interface ModuleGroup {
  module: number;
  title: string;
  lessons: LessonSummary[];
}

export const MODULE_TITLES: Record<number, string> = {
  1: "Tiles and suits",
  2: "Sets and hands",
  3: "The wall and the discard pile",
  4: "Complete hand, valid hand, and dora",
  5: "Riichi, calls and winning",
  6: "Waits, yaku and scoring",
  7: "The match",
  8: "Scoring a game",
};

/** "learn.6" -> 6. */
export function moduleOf(lesson: LessonSummary): number {
  return Number(lesson.topic.split(".")[1]);
}

/** "learn-6-5-slug" -> "6.5". */
export function lessonNumber(id: string): string {
  const m = /^learn-(\d+)-(\d+)/.exec(id);
  return m ? `${m[1]}.${m[2]}` : id;
}

export function groupByModule(lessons: LessonSummary[]): ModuleGroup[] {
  const out: ModuleGroup[] = [];
  for (const l of [...lessons].sort((a, b) => a.order - b.order)) {
    const m = moduleOf(l);
    let g = out.find((x) => x.module === m);
    if (!g) out.push((g = { module: m, title: MODULE_TITLES[m] ?? `Module ${m}`, lessons: [] }));
    g.lessons.push(l);
  }
  return out;
}

/** The lesson a learner should open next: the first one not yet complete (and unlocked). */
export function nextLesson(lessons: LessonSummary[], progress: Progress): LessonSummary | null {
  return [...lessons].sort((a, b) => a.order - b.order).find((l) => lessonStatus(l, progress) === "available") ?? null;
}
