import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import type { Question } from "@/lib/api";
import { QuizQuestion } from "./QuizQuestion";
import { TilesStep } from "./TilesStep";

const q: Question = {
  id: "q1", topic: "learn.1", source: { kind: "engine", citation: "x" }, needs_review: false,
  prompt: "Which is an honor tile?", prompt_tiles: "5p",
  choices: [{ id: "a", text: "Tile A", tiles: "5p" }, { id: "b", text: "Tile B", tiles: "3z" }],
  correct: "b", explanation: "Only `z` tiles are honors.", difficulty: "beginner", tags: [], glossary_refs: [],
};
const html = (e: React.ReactElement) => renderToStaticMarkup(e);

describe("QuizQuestion", () => {
  test("renders a labeled radio group with the tiles of each choice", () => {
    const h = html(<QuizQuestion question={q} onAnswer={() => {}} />);
    expect(h).toContain("<fieldset");
    expect(h).toContain("<legend>Which is an honor tile?</legend>");
    expect(h.match(/type="radio"/g)).toHaveLength(2);
    expect(h).toContain("West wind"); // the 3z choice is drawn as a tile
    expect(h).toContain("Check answer");
    expect(h).toContain("disabled");
    expect(h).not.toContain("Only"); // explanation hidden until answered
  });
  test("an answer saved as correct shows as done with the explanation", () => {
    const h = html(<QuizQuestion question={q} saved={{ attempts: 1, right: 1, correct: true, firstTry: true, lastCorrect: true, lastChoice: "b", topic: "learn.1" }} onAnswer={() => {}} />);
    expect(h).toContain("Correct.");
    expect(h).toContain("<code>z</code>");
    // The button stays where it was (disabled), so the layout does not jump.
    expect(h).toMatch(/<button[^>]*disabled=""[^>]*>Check answer<\/button>/);
    expect(h.indexOf("Correct.")).toBeLessThan(h.indexOf("Check answer"));
    expect(h).toContain("is-correct");
  });
});

describe("TilesStep", () => {
  test("static step shows tiles, melds and caption without buttons", () => {
    const h = html(<TilesStep step={{ type: "tiles", hand: "123m", melds: [{ type: "pon", tiles: "777p", called_from: "left" }], caption: "A **hand**." }} />);
    expect(h).toContain("<strong>hand</strong>");
    expect(h).toContain("Pon (called triplet)");
    expect(h).not.toContain("<button");
  });
  test("interactive step makes each tile a button", () => {
    const h = html(<TilesStep step={{ type: "tiles", hand: "12m", interactive: true, caption: "c" }} />);
    expect(h.match(/<button/g)).toHaveLength(2);
    expect(h).toContain("Tap a tile to hear its name.");
  });
  test("discard-only step works", () => {
    const h = html(<TilesStep step={{ type: "tiles", discards: "1m2m", caption: "c" }} />);
    expect(h).toContain("Discards, in order");
  });
});
