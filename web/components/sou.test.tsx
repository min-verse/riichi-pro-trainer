import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import { Tile } from "./Tile";

const ink = (t: string) => {
  const html = renderToStaticMarkup(<Tile tile={t} />);
  return { red: html.includes("var(--ink-red)"), blue: html.includes("var(--ink-blue)"), green: html.includes("var(--ink-green)") };
};

describe("bamboo colors (ryuuiisou)", () => {
  test.each(["2s", "3s", "4s", "6s", "8s"])("%s is green only", (t) => {
    expect(ink(t)).toEqual({ red: false, blue: false, green: true });
  });
  test.each(["5s", "7s", "9s"])("%s has red sticks", (t) => {
    expect(ink(t).red).toBe(true);
  });
  test("1s is a peacock, not green sticks only", () => {
    const i = ink("1s");
    expect(i.red && i.blue && i.green).toBe(true);
  });
});
