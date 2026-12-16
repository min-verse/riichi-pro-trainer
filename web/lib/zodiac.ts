// Yaku Zodiac (docs/ASTROLOGY.md): types, API calls and the small pure helpers
// behind the page. For fun only. Birth details are never stored.
import type { City } from "./cities";
import type { MeldType } from "./tiles";

/** A winning hand that shows a sign's yaku. Key groups are what the yaku needs. */
export interface Example {
  groups: { tiles: string; meld?: MeldType; key?: boolean }[];
  win: string;
  tsumo?: boolean;
  show_win?: boolean; // ring the winning tile: the yaku is about how it was won
  note?: string;
}

export interface Sign {
  id: string;
  name: string;
  start_month: number;
  start_day: number;
  days: number; // in a non-leap year
  tier: string;
  start_longitude: number;
  keywords: string[];
  core: string;
  shadow: string;
  example?: Example;
}

export interface Placement { sign: Sign; longitude: number }

export interface Chart {
  sun: Sign;
  moon?: Placement;
  moon_range?: Sign[];
  rising?: Placement;
  rising_unavailable?: "no-time" | "no-place" | "polar";
}

export interface ChartRequest {
  date: string; // YYYY-MM-DD, local
  time?: string; // HH:MM, local
  utc_offset_minutes: number;
  lat?: number;
  lon?: number;
}

export async function fetchSunSign(month: number, day: number): Promise<Sign> {
  const res = await fetch(`/api/zodiac/sun-sign?month=${month}&day=${day}`, { cache: "no-store" });
  if (!res.ok) throw new Error(`sun sign: ${res.status}`);
  return res.json();
}

/** POST, so that birth details never appear in a URL. */
export async function fetchChart(req: ChartRequest): Promise<Chart> {
  const res = await fetch("/api/zodiac/chart", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(req),
    cache: "no-store",
  });
  if (!res.ok) throw new Error(`chart: ${res.status}`);
  return res.json();
}

/** Minutes a zone is ahead of UTC at an instant, from the browser's own time-zone database. */
function offsetAt(zone: string, utcMs: number): number {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone: zone, hourCycle: "h23",
    year: "numeric", month: "numeric", day: "numeric", hour: "numeric", minute: "numeric", second: "numeric",
  }).formatToParts(new Date(utcMs));
  const n = (type: string) => Number(parts.find((p) => p.type === type)!.value);
  const wall = Date.UTC(n("year"), n("month") - 1, n("day"), n("hour"), n("minute"), n("second"));
  return Math.round((wall - utcMs) / 60000); // old local-mean-time offsets had seconds
}

/**
 * The UTC offset in force in a zone at a local date and time, including summer
 * time and historical changes. A wall-clock time that a clock change skipped
 * or repeated gets one of the two neighbouring offsets.
 */
export function utcOffsetMinutes(zone: string, date: string, time = "12:00"): number {
  const local = Date.parse(`${date}T${time}:00Z`);
  const first = offsetAt(zone, local);
  return offsetAt(zone, local - first * 60000);
}

/** The city's offset on a date, or undefined if this browser does not know the zone. */
export function zoneOffset(zone: string, date: string, time = ""): number | undefined {
  try {
    return utcOffsetMinutes(zone, date, time || "12:00");
  } catch {
    return undefined; // RangeError: unknown zone, or an unreadable date
  }
}

/** "+09:00", "-03:30" -> minutes; null if unreadable or beyond ±14 h. */
export function parseOffset(text: string): number | null {
  const m = /^\s*([+-−]?)\s*(\d{1,2})(?::([0-5]\d))?\s*$/.exec(text.replace("−", "-"));
  if (!m) return null;
  const minutes = (Number(m[2]) * 60 + Number(m[3] ?? 0)) * (m[1] === "-" ? -1 : 1);
  return Math.abs(minutes) <= 14 * 60 ? minutes : null;
}

export function formatOffset(minutes: number): string {
  const abs = Math.abs(minutes);
  const two = (n: number) => String(n).padStart(2, "0");
  return `${minutes < 0 ? "-" : "+"}${two(Math.floor(abs / 60))}:${two(abs % 60)}`;
}

/**
 * The request for the server. It carries no city name: only the coordinates and
 * the offset. A manual offset, when given, wins over the city's time zone.
 */
export function buildRequest(date: string, time: string, city: City | undefined, manualOffset?: number): ChartRequest {
  const offset = manualOffset ?? (city ? zoneOffset(city.zone, date, time) : undefined);
  if (offset === undefined) throw new Error("no UTC offset");
  return {
    date,
    ...(time ? { time } : {}),
    utc_offset_minutes: offset,
    ...(city ? { lat: city.lat, lon: city.lon } : {}),
  };
}

const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

/** "Feb 24 – Mar 11", or "Dec 29" for a one-day sign. */
export function dateRange(s: Sign): string {
  const start = `${MONTHS[s.start_month - 1]} ${s.start_day}`;
  if (s.days === 1) return start;
  const end = new Date(Date.UTC(2001, s.start_month - 1, s.start_day + s.days - 1));
  return `${start} – ${MONTHS[end.getUTCMonth()]} ${end.getUTCDate()}`;
}

/** The moon line: the shadow text, framed as the spec's "under stress or in private". */
export const moonBlurb = (s: Sign) => `Under stress or in private: ${s.shadow}`;

/** "a", "a or b", "a, b, or c": with the serial (Oxford) comma. */
export function listOf(items: string[], word: "and" | "or"): string {
  if (items.length < 3) return items.join(` ${word} `);
  return `${items.slice(0, -1).join(", ")}, ${word} ${items[items.length - 1]}`;
}

/** The rising line: built from the keywords, as a first impression. */
export function risingBlurb(s: Sign): string {
  const [a, b, c] = s.keywords;
  return `First impression: you come across as ${listOf([a, b, c].filter(Boolean), "and")}.`;
}

export const RISING_NOTE: Record<NonNullable<Chart["rising_unavailable"]>, string> = {
  "no-time": "A rising sign needs a birth time, so it is left out.",
  "no-place": "A rising sign needs a birth city, so it is left out.",
  polar: "Inside the polar circles the horizon does strange things, so there is no rising sign for this place. Your sun and moon signs still work.",
};
