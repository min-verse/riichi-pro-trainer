import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import { DiscardPile } from "./DiscardPile";
import { Hand } from "./Hand";
import { Meld } from "./Meld";
import { Tile } from "./Tile";

// Rendering to a string is enough to check names, structure and orientation.
const html = (el: React.ReactElement) => renderToStaticMarkup(el);

describe("Tile", () => {
  test("has an accessible name", () => {
    expect(html(<Tile tile="3s" />)).toContain('aria-label="3 of bamboo"');
    expect(html(<Tile tile="1z" />)).toContain('aria-label="East wind"');
    expect(html(<Tile tile="0p" />)).toContain('aria-label="red 5 of circles"');
  });
  test("a face-down tile hides which tile it is", () => {
    const h = html(<Tile tile="3s" faceDown />);
    expect(h).toContain('aria-label="face-down tile"');
    expect(h).not.toContain("3 of bamboo");
  });
  test("sideways swaps the dimensions", () => {
    expect(html(<Tile tile="3s" size="md" />)).toContain('width="40" height="53.33');
    expect(html(<Tile tile="3s" size="md" sideways />)).toContain('width="53.33');
  });
  test("a decorative tile is hidden from screen readers", () => {
    const h = html(<Tile tile="3s" decorative />);
    expect(h).toContain('aria-hidden="true"');
    expect(h).not.toContain("aria-label");
  });
  test.each([...Array(9)].map((_, i) => `${i + 1}m ${i + 1}p ${i + 1}s`.split(" ")).flat())("draws %s", (code) => {
    expect(html(<Tile tile={code} />)).toContain("<svg");
  });
  test.each(["1z", "2z", "3z", "4z", "5z", "6z", "7z"])("draws honor %s", (code) => {
    expect(html(<Tile tile={code} />)).toContain("<svg");
  });
  test("rejects bad input", () => {
    expect(() => html(<Tile tile="8z" />)).toThrow();
  });
});

describe("Hand", () => {
  test("lists every tile and the winning tile apart", () => {
    const h = html(<Hand tiles="123m456p" winTile="7s" />);
    expect(h.match(/<li>/g)).toHaveLength(7);
    expect(h).toContain('aria-label="Winning tile"');
    expect(h).toContain('aria-label="7 of bamboo"');
  });
  test("tiles become labeled buttons when clickable", () => {
    const h = html(<Hand tiles="12m" onTileClick={() => {}} selected={[1]} />);
    expect(h).toContain('aria-label="1 of characters, position 1"');
    expect(h).toContain('aria-pressed="true"');
    expect(h.match(/<button/g)).toHaveLength(2);
  });
  test("highlight rings every matching tile", () => {
    const h = html(<Hand tiles="1155m" highlight="5m" />);
    expect(h.match(/stroke="var\(--focus\)"/g)).toHaveLength(2);
  });
});

describe("Meld", () => {
  test("pon called from across has the middle tile sideways", () => {
    const h = html(<Meld meld={{ type: "pon", tiles: "777p", called_from: "across" }} />);
    expect(h).toContain("Pon (called triplet): 7 of circles, 7 of circles, 7 of circles, called from the across");
    expect(h.match(/viewBox="0 0 80 60"/g)).toHaveLength(1);
    // Order: upright, sideways, upright
    expect(h.indexOf('viewBox="0 0 60 80"')).toBeLessThan(h.indexOf('viewBox="0 0 80 60"'));
  });
  test("chi sideways tile is first when called from the left", () => {
    const h = html(<Meld meld={{ type: "chi", tiles: "123s", called_from: "left" }} />);
    expect(h.indexOf('viewBox="0 0 80 60"')).toBeLessThan(h.indexOf('viewBox="0 0 60 80"'));
  });
  test("concealed quad shows two face-down tiles and none sideways", () => {
    const h = html(<Meld meld={{ type: "ankan", tiles: "9999m" }} />);
    expect(h.match(/face-down tile/g)).toHaveLength(2);
    expect(h).not.toContain('viewBox="0 0 80 60"');
    expect(h).toContain("Concealed quad");
  });
  test("added quad stacks two sideways tiles", () => {
    const h = html(<Meld meld={{ type: "shouminkan", tiles: "2222s", called_from: "across" }} />);
    expect(h.match(/viewBox="0 0 80 60"/g)).toHaveLength(2);
    expect(h.match(/<li/g)).toHaveLength(3);
  });
});

describe("DiscardPile", () => {
  test("rows of six, riichi tile sideways, spoken in order", () => {
    const h = html(<DiscardPile tiles="1m2m3m4m5m6m7m8m" riichiIndex={2} />);
    expect(h.match(/<ul/g)).toHaveLength(2);
    expect(h.match(/viewBox="0 0 80 60"/g)).toHaveLength(1);
    expect(h).toContain("3: 3 of characters (riichi declared)");
  });
  test("empty pile says none", () => {
    expect(html(<DiscardPile tiles="" />)).toContain("none");
  });
});

import { TilePicker } from "./TilePicker";
describe("TilePicker", () => {
  test("toggle buttons with spoken names and result marks", () => {
    const h = html(<TilePicker label="Pick" tiles={["2m", "5m"]} selected={new Set(["2m"])} onToggle={() => {}} states={{ "2m": "right", "5m": "missed" }} />);
    expect(h).toContain('aria-pressed="true"');
    expect(h).toContain('aria-pressed="false"');
    expect(h).toContain('aria-label="2 of characters, correct"');
    expect(h).toContain('aria-label="5 of characters, a wait you missed"');
  });
});

import { GlossaryView } from "./GlossaryView";
import type { GlossaryTerm } from "@/lib/api";
describe("GlossaryView", () => {
  const terms: GlossaryTerm[] = [
    { id: "honba", topic: "learn.7", source: { kind: "official", citation: "WRC §9.4" }, needs_review: false, term: "honba", definition: "A counter.", see_also: ["renchan", "missing"], example_tiles: "123m" },
    { id: "renchan", topic: "learn.7", source: { kind: "original", citation: "x" }, needs_review: true, term: "renchan", native: "連荘", definition: "The dealer stays.", aliases: ["dealer repeat"] },
  ];
  test("renders each term with anchor, see-also link to existing terms only, and warnings", () => {
    const h = html(<GlossaryView terms={terms} />);
    expect(h).toContain('id="term-honba"');
    expect(h).toContain('href="#term-renchan"');
    expect(h).not.toContain("term-missing");
    expect(h).toContain("連荘");
    expect(h).toContain("Community term");
    expect(h).toContain("2 terms");
    expect(h).toContain('role="search"');
  });
});

import { QuizQuestion as QQ } from "./QuizQuestion";
describe("QuizQuestion modes", () => {
  const base = {
    id: "q1", topic: "train.t4.honba", source: { kind: "rules-doc", citation: "x" }, needs_review: false, prompt: "P?",
    choices: [{ id: "a", text: "A" }, { id: "b", text: "B" }], correct: "b", explanation: "Because.", difficulty: "beginner", tags: [], glossary_refs: [],
  };
  test("shows a mark toggle only when asked, with its state", () => {
    expect(html(<QQ question={base} onAnswer={() => {}} />)).not.toContain("Mark for review");
    expect(html(<QQ question={base} onAnswer={() => {}} marked={false} onToggleMark={() => {}} />)).toContain("☆ Mark for review");
    const m = html(<QQ question={base} onAnswer={() => {}} marked onToggleMark={() => {}} />);
    expect(m).toContain("★ Marked for review");
    expect(m).toContain('aria-pressed="true"');
  });
});
