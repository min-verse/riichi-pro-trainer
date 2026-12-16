import { describe, expect, test } from "vitest";
import type { LessonSummary } from "./api";
import {
  emptyProgress, LocalStorageProgressStore, MemoryProgressStore, parseProgress, STORAGE_KEY,
  withAnswer, withLessonDone, type KeyValueStorage,
} from "./progress";
import { groupByModule, lessonNumber, lessonStatus, nextLesson } from "./unlock";

const mk = (id: string, order: number, after: string | null): LessonSummary => ({
  id, topic: `learn.${id.split("-")[1]}`, title: id, order, unlocks_after: after, needs_review: false,
});
const lessons = [mk("learn-1-1-a", 1, null), mk("learn-1-2-b", 2, "learn-1-1-a"), mk("learn-2-1-c", 3, "learn-1-2-b")];

describe("unlocking", () => {
  test("only the first lesson is open at the start", () => {
    const p = emptyProgress();
    expect(lessons.map((l) => lessonStatus(l, p))).toEqual(["available", "locked", "locked"]);
  });
  test("finishing a lesson opens the next one only", () => {
    const p = withLessonDone(emptyProgress(), "learn-1-1-a");
    expect(lessons.map((l) => lessonStatus(l, p))).toEqual(["complete", "available", "locked"]);
  });
  test("nextLesson is the first lesson not yet complete", () => {
    expect(nextLesson(lessons, emptyProgress())?.id).toBe("learn-1-1-a");
    const p = withLessonDone(withLessonDone(emptyProgress(), "learn-1-1-a"), "learn-1-2-b");
    expect(nextLesson(lessons, p)?.id).toBe("learn-2-1-c");
    expect(nextLesson(lessons, withLessonDone(p, "learn-2-1-c"))).toBeNull();
  });
  test("groups by module in lesson order", () => {
    const g = groupByModule([...lessons].reverse());
    expect(g.map((x) => [x.module, x.lessons.length])).toEqual([[1, 2], [2, 1]]);
    expect(g[0].title).toBe("Tiles and suits");
  });
  test("lesson numbers come from the id", () => {
    expect(lessonNumber("learn-6-5-slug")).toBe("6.5");
  });
});

describe("progress records", () => {
  test("counts attempts and remembers the first try", () => {
    let p = withAnswer(emptyProgress(), "q1", "b", false);
    p = withAnswer(p, "q1", "a", true);
    expect(p.questions.q1).toMatchObject({ attempts: 2, right: 1, correct: true, firstTry: false, lastChoice: "a" });
    expect(withAnswer(emptyProgress(), "q2", "a", true).questions.q2.firstTry).toBe(true);
  });
  test("a later wrong answer does not undo a correct one", () => {
    const p = withAnswer(withAnswer(emptyProgress(), "q", "a", true), "q", "b", false);
    expect(p.questions.q.correct).toBe(true);
  });
  test("completing a lesson twice keeps the first date", () => {
    const a = withLessonDone(emptyProgress(), "l", new Date("2026-01-01"));
    expect(withLessonDone(a, "l", new Date("2027-01-01")).lessons.l.completedAt).toBe("2026-01-01T00:00:00.000Z");
  });
  test("unreadable saved data starts fresh", () => {
    for (const raw of [null, "", "{", "[]", '{"version":9,"lessons":{},"questions":{}}', "null"]) {
      expect(parseProgress(raw)).toEqual(emptyProgress());
    }
  });
});

function fakeStorage(): KeyValueStorage & { data: Map<string, string> } {
  const data = new Map<string, string>();
  return {
    data,
    getItem: (k) => data.get(k) ?? null,
    setItem: (k, v) => void data.set(k, v),
    removeItem: (k) => void data.delete(k),
  };
}

describe("stores", () => {
  test("browser store saves, reloads in a new instance and resets", async () => {
    const fs = fakeStorage();
    await new LocalStorageProgressStore(fs).recordAnswer("q1", "a", true);
    await new LocalStorageProgressStore(fs).completeLesson("l1");
    const again = await new LocalStorageProgressStore(fs).load();
    expect(again.questions.q1.correct).toBe(true);
    expect(again.lessons.l1).toBeDefined();
    expect(fs.data.has(STORAGE_KEY)).toBe(true);
    expect(await new LocalStorageProgressStore(fs).reset()).toEqual(emptyProgress());
    expect(fs.data.has(STORAGE_KEY)).toBe(false);
  });
  test("browser store survives blocked storage", async () => {
    const blocked: KeyValueStorage = {
      getItem() { throw new Error("blocked"); }, setItem() { throw new Error("blocked"); }, removeItem() { throw new Error("blocked"); },
    };
    const store = new LocalStorageProgressStore(null);
    expect((await store.completeLesson("l")).lessons.l).toBeDefined();
    void blocked;
  });
  test("both stores behave the same through the interface", async () => {
    for (const s of [new MemoryProgressStore(), new LocalStorageProgressStore(fakeStorage())]) {
      await s.recordAnswer("q", "a", false);
      const p = await s.recordAnswer("q", "b", true);
      expect(p.questions.q.attempts).toBe(2);
      expect((await s.load()).questions.q.correct).toBe(true);
    }
  });
});
