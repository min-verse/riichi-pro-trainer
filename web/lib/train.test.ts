import { describe, expect, test } from "vitest";
import type { GameStateDrill, HandDrill, Need } from "./api";
import {
  goalText, gradeScoring, gradeState, gradeWaits, handLabel, normalizePayment, paymentMatches, rowsFor, scoreSteps,
  sortTiles, waitDigits,
} from "./train";

describe("payments", () => {
  test.each([
    ["3900", "3900", true],
    ["3,900", "3900", true],
    ["2000 all", "2000 all", true],
    ["2000", "2000 all", true],
    ["2000ALL", "2000 all", true],
    ["1300/2600", "1300/2600", true],
    [" 1300 / 2600 ", "1300/2600", true],
    ["2600/1300", "1300/2600", false],
    ["1300", "1300/2600", false],
    ["", "3900", false],
    ["3800", "3900", false],
  ])("%s vs %s", (input, answer, ok) => {
    expect(paymentMatches(input, answer)).toBe(ok);
  });
  test("normalize", () => expect(normalizePayment("2,000 All")).toBe("2000"));
});

describe("waits", () => {
  test("sorting and exam digits", () => {
    expect(sortTiles(["5m", "2p", "1z", "2m"])).toEqual(["2m", "5m", "2p", "1z"]);
    expect(waitDigits(["6s", "2s", "3s", "5s"])).toBe("2356");
  });
  test("grades missed and wrong tiles", () => {
    expect(gradeWaits(["2m", "5m"], ["5m", "2m"]).correct).toBe(true);
    const g = gradeWaits(["2m", "9m"], ["2m", "5m", "8m"]);
    expect(g).toEqual({ correct: false, missed: ["5m", "8m"], wrong: ["9m"] });
    expect(gradeWaits([], ["2m"]).correct).toBe(false);
  });
});

const hand = (over: Partial<HandDrill["key"]> = {}, d: Partial<HandDrill> = {}): HandDrill => ({
  seed: 1, concealed: "123m456p789s2255z", melds: [], win_tile: "5z", tsumo: false, seat_wind: "S", round_wind: "E",
  riichi: true, double_riichi: false, ippatsu: false, haitei: false, houtei: false, rinshan: false, chankan: false,
  dora_indicators: "9m", honba: 0, riichi_sticks: 0,
  key: {
    yaku: [{ name: "riichi", han: 1 }], yakuman: [], dora: 0, ura: 0, han: 1, fu: 30, base: 240, limit: "", wait: "tanki",
    pay: "1000", total: 1000, fu_items: [{ name: "base", fu: 20 }, { name: "closed hand, win by ron", fu: 10 }], reading: "x", dora_tiles: ["1m"], ura_tiles: [],
    ...over,
  },
  ...d,
});

describe("scoring grade", () => {
  test("all right", () => {
    expect(gradeScoring(hand(), { yaku: ["riichi"], han: 1, fu: 30, payment: "1000" }).all).toBe(true);
  });
  test("reports each wrong part", () => {
    const g = gradeScoring(hand(), { yaku: ["riichi", "tanyao"], han: 2, fu: 40, payment: "2000" });
    expect(g.yaku).toEqual({ ok: false, missed: [], extra: ["tanyao"] });
    expect([g.han, g.fu, g.payment, g.all]).toEqual([false, false, false, false]);
    expect(gradeScoring(hand(), { yaku: [], han: 1, fu: 30, payment: "1000" }).yaku.missed).toEqual(["riichi"]);
  });
  test("limit hands need no fu, yakuman need no han", () => {
    const mangan = hand({ han: 5, limit: "mangan", base: 2000, pay: "8000", yaku: [{ name: "riichi", han: 1 }] });
    expect(gradeScoring(mangan, { yaku: ["riichi"], han: 5, fu: null, payment: "8000" }).all).toBe(true);
    const yakuman = hand({ yakuman: ["daisangen"], yaku: [], han: 0, fu: 40, limit: "yakuman", base: 8000, pay: "32000" });
    expect(gradeScoring(yakuman, { yaku: ["daisangen"], han: null, fu: null, payment: "32000" }).all).toBe(true);
  });
});

describe("score steps", () => {
  test("ordinary hand: working matches the key", () => {
    const steps = scoreSteps(hand({ han: 2, fu: 30, base: 480, pay: "2000", yaku: [{ name: "riichi", han: 1 }, { name: "tanyao", han: 1 }] }));
    expect(steps.map((s) => s.title)).toEqual(["1. Read the hand", "2. Han", "3. Fu", "4. Base points", "5. Payment"]);
    const text = steps.flatMap((s) => s.lines).join("\n");
    expect(text).toContain("30 × 16 = 480");
    expect(text).toContain("base × 4 = 1,920, rounded up to 2,000");
    expect(text).toContain("Total: 2 han.");
  });
  test("kiriage and rounding are explained", () => {
    const text = scoreSteps(hand({ han: 4, fu: 30, base: 2000 })).flatMap((s) => s.lines).join("\n");
    expect(text).toContain("30 × 64 = 1,920");
    expect(text).toContain("kiriage");
    expect(scoreSteps(hand({ fu_items: [{ name: "base", fu: 20 }, { name: "win by tsumo", fu: 2 }], fu: 30 })).flatMap((s) => s.lines).join("\n")).toContain("Total: 22 fu, rounded up to 30 fu.");
  });
  test("dealer and non-dealer tsumo splits", () => {
    const non = scoreSteps(hand({ base: 480, pay: "500/1000" }, { tsumo: true })).flatMap((s) => s.lines).join("\n");
    expect(non).toContain("the dealer pays base × 2 = 1,000 and each other player pays base × 1 = 500");
    const dealer = scoreSteps(hand({ base: 480, pay: "1000 all" }, { tsumo: true, seat_wind: "E" })).flatMap((s) => s.lines).join("\n");
    expect(dealer).toContain("Dealer tsumo: each opponent pays base × 2 = 960, rounded up to 1,000");
  });
  test("limit hand and yakuman skip fu", () => {
    expect(scoreSteps(hand({ han: 6, limit: "haneman", base: 3000 }))[2].lines[0]).toContain("Not needed");
    const y = scoreSteps(hand({ yakuman: ["suuankou"], yaku: [], han: 0, limit: "yakuman", base: 8000 }));
    expect(y[1].lines[0]).toContain("Yakuman: suuankou");
  });
});

describe("game-state grading", () => {
  const need = (over: Partial<Need>): Need => ({ way: "tsumo", reachable: true, han: 3, fu: 40, base: 1280, uma_delta: 0, ...over });
  test("accepts any han/fu worth the same base", () => {
    expect(gradeState(need({}), { han: 3, fu: 40, base: 1280 })).toEqual({ ok: true, sameValue: false });
    expect(gradeState(need({}), { han: 2, fu: 80, base: 1280 })).toEqual({ ok: true, sameValue: true });
    expect(gradeState(need({}), { han: 3, fu: 30, base: 960 }).ok).toBe(false);
  });
  test("'none' is right only when the goal is out of reach", () => {
    expect(gradeState(need({ reachable: false }), "none").ok).toBe(true);
    expect(gradeState(need({}), "none").ok).toBe(false);
    expect(gradeState(need({ reachable: false }), { han: 1, fu: 30, base: 240 }).ok).toBe(false);
    expect(gradeState(need({}), null).ok).toBe(false);
  });
});

describe("labels and text", () => {
  test("hand labels", () => {
    expect(handLabel({ han: 3, fu: 40, limit: "" })).toBe("3 han 40 fu");
    expect(handLabel({ han: 5, fu: 0, limit: "mangan" })).toBe("5 han (mangan)");
    expect(handLabel({ han: 4, fu: 30, limit: "mangan" })).toBe("4 han 30 fu (mangan)");
  });
  test("goal text", () => {
    const d = { goal: { kind: "placement", placement: 1, ties_count: false, max_fu: 60 } } as GameStateDrill;
    expect(goalText(d)).toBe("Finish 1st; a tie does not count; the hand has at most 60 fu.");
    expect(goalText({ goal: { kind: "minimize_uma_loss", ties_count: false, max_fu: 0 } } as GameStateDrill)).toContain("Lose as little uma");
  });
  test("rowsFor drops impossible cells", () => {
    const rows = [
      { han: 2, fu: 20, limit: "", base: 320, non_dealer_ron: "", non_dealer_tsumo: "400/700", dealer_ron: "", dealer_tsumo: "700 all" },
      { han: 2, fu: 30, limit: "", base: 480, non_dealer_ron: "2000", non_dealer_tsumo: "500/1000", dealer_ron: "2900", dealer_tsumo: "1000 all" },
    ];
    expect(rowsFor(rows, false, false).map((r) => r.fu)).toEqual([30]);
    expect(rowsFor(rows, false, true).map((r) => r.fu)).toEqual([20, 30]);
  });
});
