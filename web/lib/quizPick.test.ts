import { describe, expect, test } from "vitest";
import { emptyProgress, withAnswer, withMarkToggled } from "./progress";
import { availableCounts, pickQuestions } from "./quizPick";

const all = [
  { id: "w1", topic: "train.t1.simple" }, { id: "w2", topic: "train.t1.simple" },
  { id: "h1", topic: "train.t4.honba" }, { id: "h2", topic: "train.t4.honba" },
  { id: "d1", topic: "train.t6.defense" },
];
const fixed = () => 0.5;

describe("pickQuestions", () => {
  test("mixed draws from the chosen areas only", () => {
    const ids = pickQuestions(all, emptyProgress(), { prefixes: ["train.t4"], mode: "mixed", count: 10 }, fixed);
    expect(ids.sort()).toEqual(["h1", "h2"]);
  });
  test("a prefix matches whole topic parts, not partial text", () => {
    expect(pickQuestions(all, emptyProgress(), { prefixes: ["train.t"], mode: "mixed", count: 10 }, fixed)).toEqual([]);
    expect(pickQuestions(all, emptyProgress(), { prefixes: ["train.t1.simple"], mode: "mixed", count: 10 }, fixed)).toHaveLength(2);
  });
  test("no prefixes means every question; count limits the run", () => {
    expect(pickQuestions(all, emptyProgress(), { prefixes: [], mode: "mixed", count: 3 }, fixed)).toHaveLength(3);
  });
  test("weak mode takes questions of weak topics only", () => {
    let p = emptyProgress();
    for (const ok of [false, false, true]) p = withAnswer(p, "h1", "a", ok, "train.t4.honba"); // 33%
    for (const ok of [true, true, true]) p = withAnswer(p, "w1", "a", ok, "train.t1.simple");
    expect(pickQuestions(all, p, { prefixes: [], mode: "weak", count: 10 }, fixed).sort()).toEqual(["h1", "h2"]);
  });
  test("marked, shaky and new modes", () => {
    let p = withMarkToggled(emptyProgress(), "d1");
    p = withAnswer(p, "w1", "a", false, "train.t1.simple");
    p = withAnswer(p, "w2", "a", true, "train.t1.simple");
    const pick = (mode: "marked" | "shaky" | "new") => pickQuestions(all, p, { prefixes: [], mode, count: 10 }, fixed).sort();
    expect(pick("marked")).toEqual(["d1"]);
    expect(pick("shaky")).toEqual(["w1"]);
    expect(pick("new")).toEqual(["d1", "h1", "h2"]);
  });
  test("available counts per mode", () => {
    const p = withMarkToggled(emptyProgress(), "d1");
    expect(availableCounts(all, p, [])).toEqual({ mixed: 5, weak: 0, marked: 1, shaky: 0, new: 5 });
  });
});
