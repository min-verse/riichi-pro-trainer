import { describe, expect, test } from "vitest";
import {
  emptyProgress, parseProgress, withAnswer, withDrill, withMarkToggled, withLessonDone, type Progress,
} from "./progress";
import { advance, answer, currentId, REVIEW_LIMIT, shuffle, startSession, untilReview, type QuizSession } from "./quizSession";
import { isShaky, isWeak, topicAt, topicLabel, topicStats, weakTopics } from "./stats";

const ids = ["a", "b", "c", "d", "e", "f"];
/** Answers the current question and moves on. */
const step = (s: QuizSession, ok: boolean) => advance(answer(s, ok));

describe("quiz session", () => {
  test("all right: runs through and ends with a summary", () => {
    let s = startSession(ids);
    for (const id of ids) {
      expect(currentId(s)).toBe(id);
      s = step(s, true);
    }
    expect(s.phase).toBe("summary");
    expect([s.right, s.total, s.reviewPasses]).toEqual([6, 6, 0]);
    expect(currentId(s)).toBeNull();
  });
  test("cannot move on before answering", () => {
    const s = startSession(ids);
    expect(advance(s)).toBe(s);
  });
  test("one answer counts per question", () => {
    let s = answer(startSession(ids), false);
    s = answer(s, true);
    expect([s.right, s.total, s.missed]).toEqual([0, 1, ["a"]]);
  });
  test("the third wrong answer forces a review pass of the missed questions", () => {
    let s = startSession(ids);
    s = step(s, false); // a
    s = step(s, true); // b
    s = step(s, false); // c
    expect(untilReview(s)).toBe(1);
    s = step(s, false); // d: third miss -> review
    expect(s.phase).toBe("review");
    expect(s.reviewPasses).toBe(1);
    expect(currentId(s)).toBe("a");
    // a wrong try in review keeps the same question
    s = answer(s, false);
    expect(s.answered).toBe(false);
    expect(advance(s)).toBe(s);
    s = step(s, true);
    expect(currentId(s)).toBe("c");
    s = step(s, true);
    expect(currentId(s)).toBe("d");
    s = step(s, true); // review done: back to the plan, next is e
    expect(s.phase).toBe("asking");
    expect(currentId(s)).toBe("e");
    expect(s.missed).toEqual([]);
    expect(untilReview(s)).toBe(REVIEW_LIMIT);
    expect(s.allMissed).toEqual(["a", "c", "d"]);
    // review answers are not counted in the score
    expect([s.right, s.total]).toEqual([1, 4]);
  });
  test("review at the very end still returns to the summary", () => {
    let s = startSession(["a", "b", "c"]);
    s = step(step(step(s, false), false), false);
    expect(s.phase).toBe("review");
    for (let i = 0; i < 3; i++) s = step(s, true);
    expect(s.phase).toBe("summary");
  });
  test("misses below the limit do not force a review", () => {
    let s = startSession(ids);
    s = step(step(s, false), false);
    expect(s.phase).toBe("asking");
    s = step(step(step(step(s, true), true), true), true);
    expect(s.phase).toBe("summary");
    expect(s.allMissed).toEqual(["a", "b"]);
  });
  test("a second review can happen later in the same run", () => {
    let s = startSession(["1", "2", "3", "4", "5", "6", "7"]);
    for (let i = 0; i < 3; i++) s = step(s, false);
    for (let i = 0; i < 3; i++) s = step(s, true); // review
    for (let i = 0; i < 3; i++) s = step(s, false);
    expect(s.phase).toBe("review");
    expect(s.reviewPasses).toBe(2);
    expect(s.review).toEqual(["4", "5", "6"]);
  });
  test("an empty run is already a summary", () => {
    expect(startSession([]).phase).toBe("summary");
  });
  test("shuffle keeps every item and is repeatable with a fixed source", () => {
    let seed = 1;
    const rnd = () => ((seed = (seed * 16807) % 2147483647) / 2147483647);
    const a = shuffle(ids, rnd);
    seed = 1;
    expect(shuffle(ids, rnd)).toEqual(a);
    expect([...a].sort()).toEqual(ids);
  });
});

describe("progress v2", () => {
  test("answers keep topic, right count and the latest result", () => {
    let p = withAnswer(emptyProgress(), "q", "a", false, "train.t4.honba");
    p = withAnswer(p, "q", "b", true);
    expect(p.questions.q).toEqual({ attempts: 2, right: 1, correct: true, firstTry: false, lastCorrect: true, lastChoice: "b", topic: "train.t4.honba" });
  });
  test("marks toggle on and off", () => {
    const p = withMarkToggled(emptyProgress(), "q");
    expect(p.marked).toEqual({ q: true });
    expect(withMarkToggled(p, "q").marked).toEqual({});
  });
  test("drill results add up", () => {
    let p = withDrill(emptyProgress(), "scoring", true);
    p = withDrill(withDrill(p, "scoring", false), "table", true);
    expect(p.drills).toEqual({ scoring: { attempts: 2, right: 1 }, table: { attempts: 1, right: 1 } });
  });
  test("version 1 data is upgraded without losing lessons or answers", () => {
    const v1 = JSON.stringify({
      version: 1, lessons: { l1: { completedAt: "2026-01-01T00:00:00.000Z" } },
      questions: { "q-learn-1-1-x": { attempts: 3, correct: true, firstTry: false, lastChoice: "a" } },
    });
    const p = parseProgress(v1);
    expect(p.version).toBe(2);
    expect(p.lessons.l1).toBeDefined();
    expect(p.questions["q-learn-1-1-x"]).toMatchObject({ attempts: 3, right: 1, correct: true, lastCorrect: true });
    expect(p.marked).toEqual({});
  });
  test("unknown versions and junk start fresh", () => {
    for (const raw of ['{"version":3,"lessons":{},"questions":{}}', "{", "null", '{"version":2}']) {
      expect(parseProgress(raw)).toEqual(emptyProgress());
    }
  });
});

function withTry(p: Progress, id: string, topic: string, results: boolean[]): Progress {
  return results.reduce((acc, ok) => withAnswer(acc, id, "a", ok, topic), p);
}

describe("weak topics", () => {
  test("accuracy per topic and per area", () => {
    let p = emptyProgress();
    p = withTry(p, "q1", "train.t4.honba", [true, false]);
    p = withTry(p, "q2", "train.t4.honba", [false, false]);
    p = withTry(p, "q3", "train.t4.oka", [true]);
    const by3 = topicStats(p, 3, "train.");
    expect(by3.map((s) => [s.topic, s.attempts, s.right, s.questions])).toEqual([["train.t4.honba", 4, 1, 2], ["train.t4.oka", 1, 1, 1]]);
    const by2 = topicStats(p, 2, "train.");
    expect(by2).toHaveLength(1);
    expect(by2[0]).toMatchObject({ topic: "train.t4", attempts: 5, right: 2 });
    expect(by2[0].accuracy).toBeCloseTo(0.4);
  });
  test("needs enough attempts and low accuracy; weakest first", () => {
    let p = emptyProgress();
    p = withTry(p, "a", "train.t1.simple", [false, false]); // only 2 attempts: not yet weak
    p = withTry(p, "b", "train.t6.defense", [false, false, true]); // 33%
    p = withTry(p, "c", "train.t5.uma", [false, true, true, true]); // 75%: fine
    p = withTry(p, "d", "train.t4.honba", [false, false, false, true]); // 25%
    expect(weakTopics(p).map((s) => s.topic)).toEqual(["train.t4.honba", "train.t6.defense"]);
    expect(isWeak({ topic: "x", attempts: 3, right: 2, questions: 1, accuracy: 2 / 3 })).toBe(true);
    expect(isWeak({ topic: "x", attempts: 10, right: 7, questions: 1, accuracy: 0.7 })).toBe(false);
  });
  test("learn-topic records are kept out of the weak list", () => {
    const p = withTry(emptyProgress(), "q", "learn.2", [false, false, false]);
    expect(weakTopics(p)).toEqual([]);
    expect(topicStats(p, 2, "learn.")[0].topic).toBe("learn.2");
  });
  test("records without a topic are skipped", () => {
    expect(topicStats(withTry(emptyProgress(), "q", "", [false]))).toEqual([]);
  });
  test("shaky questions", () => {
    const wrongLast = withTry(emptyProgress(), "q", "t", [true, false]).questions.q;
    expect(isShaky(wrongLast)).toBe(true);
    expect(isShaky(withTry(emptyProgress(), "q", "t", [false, true]).questions.q)).toBe(false);
    expect(isShaky(withTry(emptyProgress(), "q", "t", [false, false, true]).questions.q)).toBe(true);
    expect(isShaky(undefined)).toBe(false);
  });
  test("labels", () => {
    expect(topicLabel("train.t4.honba")).toBe("Match rules: honba");
    expect(topicLabel("train.t9.new")).toBe("train.t9.new");
    expect(topicAt("train.t4.honba", 2)).toBe("train.t4");
  });
  test("lessons still complete as before", () => {
    expect(withLessonDone(emptyProgress(), "l").lessons.l).toBeDefined();
  });
});
