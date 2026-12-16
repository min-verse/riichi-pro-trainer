// The share image: a 1200×630 picture drawn on a canvas in the browser. It
// shows sign names and keywords only, never the birth date, time or place.
import { listOf, type Chart, type Sign } from "./zodiac";

export interface ShareRow { label: string; name: string; detail: string }

export function shareRows(chart: Chart): ShareRow[] {
  const words = (s: Sign) => s.keywords.join(" · ");
  const rows: ShareRow[] = [{ label: "Sun", name: chart.sun.name, detail: words(chart.sun) }];
  if (chart.moon) rows.push({ label: "Moon", name: chart.moon.sign.name, detail: words(chart.moon.sign) });
  else if (chart.moon_range?.length) {
    rows.push({ label: "Moon", name: listOf(chart.moon_range.map((s) => s.name), "or"), detail: "birth time unknown" });
  }
  if (chart.rising) rows.push({ label: "Rising", name: chart.rising.sign.name, detail: words(chart.rising.sign) });
  return rows;
}

export function shareText(chart: Chart): string {
  return `My Yaku Zodiac: ${shareRows(chart).map((r) => `${r.label} ${r.name}`).join(", ")}. Just for fun.`;
}

/** Draws the card in the current theme's colors and returns it as a PNG. */
export async function drawShareImage(chart: Chart): Promise<Blob> {
  await document.fonts.ready;
  const css = getComputedStyle(document.documentElement);
  const color = (name: string) => css.getPropertyValue(name).trim();
  const canvas = document.createElement("canvas");
  canvas.width = 1200;
  canvas.height = 630;
  const g = canvas.getContext("2d");
  if (!g) throw new Error("no canvas");
  const font = (size: number, weight: number) => `${weight} ${size}px "Nunito Variable", system-ui, sans-serif`;

  g.fillStyle = color("--bg");
  g.fillRect(0, 0, 1200, 630);
  g.fillStyle = color("--surface");
  g.beginPath();
  g.roundRect(40, 40, 1120, 550, 32);
  g.fill();

  g.fillStyle = color("--text");
  g.font = font(48, 800);
  g.fillText("My Yaku Zodiac", 90, 125);
  shareRows(chart).forEach((row, i) => {
    const y = 215 + i * 115;
    g.fillStyle = color("--muted");
    g.font = font(30, 600);
    g.fillText(row.label, 90, y);
    g.fillStyle = color("--accent");
    g.font = font(52, 800);
    g.fillText(row.name, 260, y, 850); // the last argument squeezes long names to fit
    g.fillStyle = color("--muted");
    g.font = font(26, 500);
    g.fillText(row.detail, 260, y + 40, 850);
  });
  g.fillStyle = color("--muted");
  g.font = font(24, 500);
  g.fillText("For fun only. Not astrology, not advice. · Riichi Pro Trainer", 90, 555);

  return new Promise((resolve, reject) => canvas.toBlob((b) => (b ? resolve(b) : reject(new Error("no image"))), "image/png"));
}
