import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { ZodiacResult } from "@/components/ZodiacResult";
import { CITIES } from "./cities";
import { shareRows, shareText } from "./shareImage";
import { buildRequest, dateRange, formatOffset, parseOffset, risingBlurb, utcOffsetMinutes, type Chart, type Sign } from "./zodiac";

const sign = (name: string, over: Partial<Sign> = {}): Sign => ({
  id: name.toLowerCase(), name, start_month: 2, start_day: 24, days: 16, tier: "Very common", start_longitude: 335.9,
  keywords: ["warm", "welcoming", "reliable"], core: `${name} core.`, shadow: `${name} shadow.`, ...over,
});

describe("time zones", () => {
  it("applies summer time, history and half hours", () => {
    expect(utcOffsetMinutes("Asia/Tokyo", "2000-01-01", "21:00")).toBe(540);
    expect(utcOffsetMinutes("America/New_York", "1990-07-04", "12:00")).toBe(-240);
    expect(utcOffsetMinutes("America/New_York", "1990-01-04", "12:00")).toBe(-300);
    expect(utcOffsetMinutes("Asia/Kolkata", "1980-05-05")).toBe(330);
    expect(utcOffsetMinutes("Europe/London", "1970-01-15")).toBe(60); // British Standard Time experiment
    // Either side of the 2024 spring change.
    expect(utcOffsetMinutes("America/New_York", "2024-03-10", "01:30")).toBe(-300);
    expect(utcOffsetMinutes("America/New_York", "2024-03-10", "03:30")).toBe(-240);
  });
  it("knows every listed zone, within the API's limits", () => {
    for (const c of CITIES) {
      expect(Math.abs(utcOffsetMinutes(c.zone, "1995-06-15")), c.name).toBeLessThanOrEqual(840);
      expect(Math.abs(c.lat), c.name).toBeLessThanOrEqual(90);
      expect(Math.abs(c.lon), c.name).toBeLessThanOrEqual(180);
    }
    expect(new Set(CITIES.map((c) => c.id)).size).toBe(CITIES.length);
  });
  it("reads and writes manual offsets", () => {
    expect([parseOffset("+09:00"), parseOffset("-3:30"), parseOffset("−05:00"), parseOffset("5")]).toEqual([540, -210, -300, 300]);
    for (const bad of ["", "abc", "+15:00", "+09:75"]) expect(parseOffset(bad), bad).toBeNull();
    for (const m of [0, 540, -210, 345]) expect(parseOffset(formatOffset(m))).toBe(m);
  });
  it("builds the request from a city or a manual offset", () => {
    const tokyo = CITIES.find((c) => c.name === "Tokyo, Japan")!;
    expect(buildRequest("2000-01-01", "21:00", tokyo, 0)).toEqual({ date: "2000-01-01", time: "21:00", utc_offset_minutes: 540, lat: 35.69, lon: 139.69 });
    expect(buildRequest("2000-01-01", "", undefined, -300)).toEqual({ date: "2000-01-01", utc_offset_minutes: -300 });
  });
});

describe("result", () => {
  it("formats date ranges", () => {
    expect(dateRange(sign("Pinfu"))).toBe("Feb 24 – Mar 11");
    expect(dateRange(sign("Suukantsu", { start_month: 12, start_day: 29, days: 1 }))).toBe("Dec 29");
  });
  it("uses core for the sun, shadow for the moon, keywords for rising", () => {
    const chart: Chart = {
      sun: sign("Pinfu"),
      moon: { sign: sign("Toitoi"), longitude: 100 },
      rising: { sign: sign("Riichi", { keywords: ["methodical", "patient", "committed"] }), longitude: 282 },
    };
    const html = renderToStaticMarkup(<ZodiacResult chart={chart} />);
    expect(html).toContain("Pinfu core.");
    expect(html).toContain("Toitoi shadow.");
    expect(html).not.toContain("Toitoi core.");
    expect(html).toContain("come across as methodical, patient and committed.");
    expect(risingBlurb(sign("X", { keywords: ["a", "b"] }))).toContain("a and b.");
    expect(shareRows(chart).map((r) => r.label)).toEqual(["Sun", "Moon", "Rising"]);
  });
  it("shows a moon range and no rising sign when the time is unknown", () => {
    const chart: Chart = { sun: sign("Pinfu"), moon_range: [sign("Toitoi"), sign("Chanta")], rising_unavailable: "no-time" };
    const html = renderToStaticMarkup(<ZodiacResult chart={chart} />);
    expect(html).toContain("Toitoi or Chanta");
    expect(html).toContain("needs a birth time");
    expect(html).not.toContain("Rising sign:");
    expect(shareText(chart)).toBe("My Yaku Zodiac: Sun Pinfu, Moon Toitoi or Chanta. Just for fun.");
  });
  it("explains a polar birthplace", () => {
    const html = renderToStaticMarkup(<ZodiacResult chart={{ sun: sign("Pinfu"), moon: { sign: sign("Toitoi"), longitude: 1 }, rising_unavailable: "polar" }} />);
    expect(html).toContain("polar circles");
  });
});
