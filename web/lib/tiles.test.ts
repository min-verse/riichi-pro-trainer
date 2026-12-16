import { describe, expect, test } from "vitest";
import { parseTiles, tileCode, tileName } from "./tiles";

describe("parseTiles", () => {
  test("parses suits and honors in order", () => {
    expect(parseTiles("123m456p789s1122z").map(tileCode)).toEqual([
      "1m", "2m", "3m", "4p", "5p", "6p", "7s", "8s", "9s", "1z", "1z", "2z", "2z",
    ]);
  });
  test("reads 0 as a red five", () => {
    const [t] = parseTiles("0p");
    expect(t).toEqual({ suit: "p", num: 5, red: true });
    expect(tileCode(t)).toBe("0p");
  });
  test("allows whitespace and the empty string", () => {
    expect(parseTiles("12m 34p")).toHaveLength(4);
    expect(parseTiles("")).toEqual([]);
  });
  test.each(["12", "m", "8z", "0z", "1x", "12m3"])("rejects %s", (s) => {
    expect(() => parseTiles(s)).toThrow();
  });
});

describe("tileName", () => {
  test("matches the Go engine wording", () => {
    expect(tileName({ suit: "s", num: 3 })).toBe("3 of bamboo");
    expect(tileName({ suit: "m", num: 1 })).toBe("1 of characters");
    expect(tileName({ suit: "p", num: 9 })).toBe("9 of circles");
    expect(tileName({ suit: "z", num: 1 })).toBe("East wind");
    expect(tileName({ suit: "z", num: 7 })).toBe("Red dragon");
  });
});

import { removeOne } from "./tiles";
describe("removeOne", () => {
  test("takes one copy out of a compact hand", () => {
    expect(removeOne("23456667p345s", "6p")).toBe("2345667p345s");
    expect(removeOne("11m22p", "2p")).toBe("11m2p");
    expect(removeOne("123m", "9m")).toBe("123m");
  });
});
