import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { ZodiacResult } from "@/components/ZodiacResult";
import { readFileSync } from "node:fs";
import { cityLabel, fold, indexCities, type City, type CityFile } from "./cities";
import { shareRows, shareText } from "./shareImage";
import { buildRequest, dateRange, formatOffset, listOf, parseOffset, risingBlurb, utcOffsetMinutes, zoneOffset, type Chart, type Sign } from "./zodiac";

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
  it("reads and writes manual offsets", () => {
    expect([parseOffset("+09:00"), parseOffset("-3:30"), parseOffset("−05:00"), parseOffset("5")]).toEqual([540, -210, -300, 300]);
    for (const bad of ["", "abc", "+15:00", "+09:75"]) expect(parseOffset(bad), bad).toBeNull();
    for (const m of [0, 540, -210, 345]) expect(parseOffset(formatOffset(m))).toBe(m);
  });
  it("builds the request from a city or a manual offset, without the city's name", () => {
    const tokyo: City = { name: "Tokyo", region: "Tokyo", country: "Japan", lat: 35.69, lon: 139.69, zone: "Asia/Tokyo" };
    expect(buildRequest("2000-01-01", "21:00", tokyo)).toEqual({ date: "2000-01-01", time: "21:00", utc_offset_minutes: 540, lat: 35.69, lon: 139.69 });
    expect(buildRequest("2000-01-01", "21:00", tokyo, 0).utc_offset_minutes).toBe(0); // manual wins, place kept
    expect(buildRequest("2000-01-01", "", undefined, -300)).toEqual({ date: "2000-01-01", utc_offset_minutes: -300 });
    expect(zoneOffset("Nowhere/Town", "2000-01-01")).toBeUndefined();
    expect(() => buildRequest("2000-01-01", "", { ...tokyo, zone: "Nowhere/Town" })).toThrow();
  });
});

describe("offline city search", () => {
  const file: CityFile = JSON.parse(readFileSync(new URL("../public/data/cities.json", import.meta.url), "utf8"));
  const index = indexCities(file);
  const first = (q: string) => { const [c] = index.search(q); return c && cityLabel(c); };

  it("holds the whole cities15000 list, with usable places and zones", () => {
    expect(file.rows.length).toBeGreaterThan(30000);
    for (const [name, , , admin, lat, lon, zone] of file.rows) {
      if (!(Math.abs(lat) <= 90 && Math.abs(lon) <= 180 && file.zones[zone] && file.admins[admin] !== undefined)) throw new Error(`bad row ${name}`);
    }
    for (const z of file.zones) expect(zoneOffset(z, "1995-06-15"), z).toBeDefined();
  });
  it("ranks by match, then population, ignoring accents and punctuation", () => {
    expect(first("tokyo")).toBe("Tokyo, Japan");
    expect(first("london")).toBe("London, England, United Kingdom");
    expect(first("sao pau")).toMatch(/^São Paulo, .*Brazil$/);
    expect(first("TROMSO")).toMatch(/^Tromsø, .*Norway$/);
    expect(fold("  Saint-Étienne ")).toBe("saint etienne");
  });
  it("narrows by region or country after a comma", () => {
    expect(first("london, canada")).toBe("London, Ontario, Canada");
    expect(first("paris, texas")).toBe("Paris, Texas, United States");
    expect(index.search("paris, texas")[0].zone).toBe("America/Chicago");
  });
  it("returns a short list, and nothing for one letter or nonsense", () => {
    expect(index.search("san")).toHaveLength(10);
    expect(index.search("a")).toEqual([]);
    expect(index.search("qqqqzz")).toEqual([]);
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
    expect(html).toContain("come across as methodical, patient, and committed.");
    expect(risingBlurb(sign("X", { keywords: ["a", "b"] }))).toContain("a and b.");
    expect(listOf(["a", "b", "c"], "or")).toBe("a, b, or c");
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

describe("example hands", () => {
  const data: Sign[] = JSON.parse(readFileSync(new URL("../../data/zodiac/yaku-zodiac.json", import.meta.url), "utf8"));
  const draw = (id: string) => renderToStaticMarkup(<ZodiacResult chart={{ sun: data.find((s) => s.id === id)! }} />);
  const count = (html: string, part: RegExp) => html.match(part)?.length ?? 0;

  it("draws every sign's hand", () => {
    for (const s of data) expect(draw(s.id), s.id).toContain(`Example hand for ${s.name}`);
  });
  it("greys out only what the yaku does not need", () => {
    expect(count(draw("pinfu"), /class="dim"|example-group dim/g)).toBe(0);
    const dragons = draw("daisangen");
    expect(count(dragons, /class="dim"/g)).toBe(5); // 234m and the pair
    expect(count(dragons, /example-group dim/g)).toBe(0); // the three dragon pons stay bright
  });
  it("rings only the winning tile for a yaku about how the hand was won", () => {
    const html = draw("haitei-raoyue");
    expect(html).toContain("winning one");
    expect(count(html, /stroke="var\(--focus\)"/g)).toBe(1);
    expect(count(html, /class="dim"/g)).toBe(10); // all but the winner of the 11 tiles in hand
    expect(count(html, /example-group dim/g)).toBe(1); // the called sequence
  });
});
