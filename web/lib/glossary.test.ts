import { describe, expect, test } from "vitest";
import type { GlossaryTerm } from "./api";
import { groupByLetter, indexLetter, matchesQuery, termNote } from "./glossary";

const t = (over: Partial<GlossaryTerm>): GlossaryTerm => ({
  id: "x", topic: "learn.1", source: { kind: "official", citation: "c" }, needs_review: false, term: "dealer",
  definition: "The player in the East seat.", ...over,
});

describe("glossary search", () => {
  test("matches name, aliases, native name and definition; every word must match", () => {
    const d = t({ aliases: ["oya"], native: "親" });
    expect(matchesQuery(d, "")).toBe(true);
    expect(matchesQuery(d, "DEAL")).toBe(true);
    expect(matchesQuery(d, "oya")).toBe(true);
    expect(matchesQuery(d, "親")).toBe(true);
    expect(matchesQuery(d, "east seat")).toBe(true);
    expect(matchesQuery(d, "east north")).toBe(false);
    expect(matchesQuery(d, "zzz")).toBe(false);
  });
  test("grouping is alphabetical with one section per letter", () => {
    const g = groupByLetter([t({ id: "1", term: "uma" }), t({ id: "2", term: "Dora" }), t({ id: "3", term: "dealer" }), t({ id: "4", term: "13 orphans" })]);
    expect(g.map((s) => [s.letter, s.terms.map((x) => x.term)])).toEqual([["#", ["13 orphans"]], ["D", ["dealer", "Dora"]], ["U", ["uma"]]]);
    expect(indexLetter("  ura dora")).toBe("U");
  });
  test("notes for unconfirmed and community terms", () => {
    expect(termNote(t({}))).toBeNull();
    expect(termNote(t({ needs_review: true }))).toContain("Not fully confirmed");
    expect(termNote(t({ needs_review: true, source: { kind: "original", citation: "" } }))).toContain("Community term");
  });
});
