// An SVG mahjong tile. All artwork here is original: circles, bamboo sticks
// and plain characters drawn in code, not a copy of any commercial tile set.
// The face is always light with dark ink, so a tile reads the same in light
// and dark mode (colors come from CSS variables in globals.css).
import type { ReactElement } from "react";
import { GLYPHS } from "@/lib/glyphs";
import { parseTiles, tileName, type TileId } from "@/lib/tiles";

export type TileSize = "sm" | "md" | "lg";
const WIDTH: Record<TileSize, number> = { sm: 28, md: 40, lg: 56 };

export interface TileProps {
  /** One tile in compact notation, e.g. "3p" (0m/0p/0s = red five). */
  tile: string | TileId;
  size?: TileSize;
  /** Turned 90 degrees, as a called or riichi tile is placed. */
  sideways?: boolean;
  faceDown?: boolean;
  /** Draw an emphasis ring. */
  highlight?: boolean;
  /** Use inside a control that already has its own label. */
  decorative?: boolean;
}

const INK = {
  dark: "var(--ink-dark)",
  red: "var(--ink-red)",
  green: "var(--ink-green)",
  blue: "var(--ink-blue)",
};

// Centers of the circles on each pin tile (1-9), in a 60 x 80 face.
const PIN: Record<number, [number, number][]> = {
  1: [[30, 40]],
  2: [[30, 24], [30, 56]],
  3: [[17, 20], [30, 40], [43, 60]],
  4: [[19, 26], [41, 26], [19, 54], [41, 54]],
  5: [[19, 26], [41, 26], [30, 40], [19, 54], [41, 54]],
  6: [[19, 22], [41, 22], [19, 40], [41, 40], [19, 58], [41, 58]],
  7: [[16, 17], [30, 25], [44, 33], [19, 52], [41, 52], [19, 66], [41, 66]],
  8: [[20, 18], [40, 18], [20, 32], [40, 32], [20, 48], [40, 48], [20, 62], [40, 62]],
  9: [[16, 22], [30, 22], [44, 22], [16, 40], [30, 40], [44, 40], [16, 58], [30, 58], [44, 58]],
};
const PIN_R: Record<number, number> = { 1: 14, 2: 10, 3: 8.5, 4: 9, 5: 9, 6: 8.5, 7: 7, 8: 7, 9: 6.5 };

// Sticks on each sou tile: [x, y, height, color]. Color carries meaning: the
// green-dragon-and-bamboo yakuman (ryuuiisou) uses only 2, 3, 4, 6 and 8 of
// bamboo, so those tiles are green throughout. 5, 7 and 9 each carry red
// sticks (5: the middle one; 7: the top one; 9: the middle column), and the
// 1 is a peacock, so none of those can be mistaken for an all-green tile.
// The 8 is drawn separately (two "M" shapes), see Sou8 below.
type Stick = [number, number, number, "green" | "red"];
const SOU: Record<number, Stick[]> = {
  2: [[30, 24, 26, "green"], [30, 56, 26, "green"]],
  3: [[30, 24, 26, "green"], [20, 56, 26, "green"], [40, 56, 26, "green"]],
  4: [[20, 26, 24, "green"], [40, 26, 24, "green"], [20, 56, 24, "green"], [40, 56, 24, "green"]],
  5: [[19, 26, 24, "green"], [41, 26, 24, "green"], [30, 41, 20, "red"], [19, 56, 24, "green"], [41, 56, 24, "green"]],
  6: [[18, 26, 24, "green"], [30, 26, 24, "green"], [42, 26, 24, "green"], [18, 56, 24, "green"], [30, 56, 24, "green"], [42, 56, 24, "green"]],
  7: [[30, 17, 16, "red"], [18, 40, 18, "green"], [30, 40, 18, "green"], [42, 40, 18, "green"], [18, 62, 18, "green"], [30, 62, 18, "green"], [42, 62, 18, "green"]],
  9: [[16, 20, 16, "green"], [30, 20, 16, "red"], [44, 20, 16, "green"], [16, 40, 16, "green"], [30, 40, 16, "red"], [44, 40, 16, "green"], [16, 60, 16, "green"], [30, 60, 16, "red"], [44, 60, 16, "green"]],
};

const KANJI_NUM = ["一", "二", "三", "四", "五", "六", "七", "八", "九"];
const WIND_KANJI = ["東", "南", "西", "北"];

/**
 * One character drawn as an outline (see lib/glyphs.ts), centerd on x, with its
 * baseline at y. No font is involved, so it looks the same everywhere.
 */
function Char({ ch, x, y, size, fill }: { ch: string; x: number; y: number; size: number; fill: string }) {
  const g = GLYPHS[ch];
  const k = size / 100;
  return <path d={g.d} fill={fill} transform={`translate(${x - ((g.x1 + g.x2) / 2) * k} ${y}) scale(${k})`} />;
}

function Pin({ n }: { n: number }) {
  const r = PIN_R[n];
  return (
    <>
      {PIN[n].map(([x, y], i) => (
        <g key={i}>
          <circle cx={x} cy={y} r={r} fill="none" stroke={n === 1 || i % 2 ? INK.blue : INK.green} strokeWidth={r * 0.28} />
          <circle cx={x} cy={y} r={r * 0.5} fill={n === 1 || i % 2 ? INK.green : INK.blue} />
          <circle cx={x} cy={y} r={r * 0.2} fill={INK.red} />
        </g>
      ))}
    </>
  );
}

function Stick1({ x, y, h, c, angle = 0 }: { x: number; y: number; h: number; c: "green" | "red"; angle?: number }) {
  return (
    <g transform={angle ? `rotate(${angle} ${x} ${y})` : undefined}>
      <rect x={x - 3.5} y={y - h / 2} width={7} height={h} rx={3.5} fill={INK[c]} />
      <rect x={x - 3.5} y={y - 1} width={7} height={2} fill="var(--tile-face)" opacity={0.85} />
    </g>
  );
}

/** 8 of bamboo: a "W" on top and an "M" below it. All sticks green. */
function Sou8() {
  // flip=1 gives the M (inner sticks meet at the bottom); flip=-1 gives the W (they meet at the top).
  const m = (cy: number, flip: 1 | -1) => (
    <>
      <Stick1 x={14} y={cy} h={24} c="green" />
      <Stick1 x={24} y={cy} h={25} c="green" angle={-18 * flip} />
      <Stick1 x={36} y={cy} h={25} c="green" angle={18 * flip} />
      <Stick1 x={46} y={cy} h={24} c="green" />
    </>
  );
  return (
    <>
      {m(27, -1)}
      {m(57, 1)}
    </>
  );
}

/** 1 of bamboo: a peacock facing left, with a fanned tail. */
function Peacock() {
  const base = { x: 30, y: 56 };
  return (
    <g>
      {[-10, 12, 34, 56].map((a) => (
        <g key={a} transform={`rotate(${a} ${base.x} ${base.y})`}>
          <ellipse cx={base.x} cy={base.y - 13} rx={4} ry={12} fill={INK.green} />
          <circle cx={base.x} cy={base.y - 22} r={3} fill={INK.blue} />
          <circle cx={base.x} cy={base.y - 22} r={1.2} fill={INK.red} />
        </g>
      ))}
      <ellipse cx={26} cy={58} rx={12} ry={7} fill={INK.blue} />
      <path d="M17 56 Q11 46 14 36" stroke={INK.blue} strokeWidth={5} fill="none" strokeLinecap="round" />
      <circle cx={14} cy={34} r={4.2} fill={INK.blue} />
      <path d="M10.5 33 L5 35 L10.5 37 Z" fill={INK.red} />
      <path d="M13 30 L12 25 M15.5 30 L16 25" stroke={INK.red} strokeWidth={1.6} strokeLinecap="round" />
      <path d="M24 65 L24 71 M30 65 L30 71" stroke={INK.dark} strokeWidth={1.8} strokeLinecap="round" />
    </g>
  );
}

function Sou({ n }: { n: number }) {
  if (n === 1) return <Peacock />;
  if (n === 8) return <Sou8 />;
  return (
    <>
      {SOU[n].map(([x, y, h, c], i) => (
        <Stick1 key={i} x={x} y={y} h={h} c={c} />
      ))}
    </>
  );
}

function Face({ t }: { t: TileId }) {
  switch (t.suit) {
    case "m":
      return (
        <>
          <Char ch={KANJI_NUM[t.num - 1]} x={30} y={41} size={26} fill={INK.dark} />
          <Char ch="萬" x={30} y={67} size={22} fill={INK.red} />
        </>
      );
    case "p":
      return <Pin n={t.num} />;
    case "s":
      return <Sou n={t.num} />;
    default:
      if (t.num <= 4) {
        return <Char ch={WIND_KANJI[t.num - 1]} x={30} y={55} size={40} fill={INK.dark} />;
      }
      if (t.num === 5) {
        return <rect x={14} y={20} width={32} height={42} rx={7} fill="none" stroke={INK.blue} strokeWidth={3.5} />;
      }
      return (
        <Char ch={t.num === 6 ? "發" : "中"} x={30} y={55} size={40} fill={t.num === 6 ? INK.green : INK.red} />
      );
  }
}

export function Tile({ tile, size = "md", sideways = false, faceDown = false, highlight = false, decorative = false }: TileProps) {
  const t = typeof tile === "string" ? parseTiles(tile)[0] : tile;
  if (!t) throw new Error("Tile needs one tile");
  const label = faceDown ? "face-down tile" : tileName(t);
  const w = WIDTH[size];
  const h = (w * 4) / 3;
  const [vw, vh] = sideways ? [80, 60] : [60, 80];
  // A sideways tile is the upright drawing turned a quarter turn clockwise.
  const place = sideways ? "translate(80 0) rotate(90)" : undefined;

  const body: ReactElement = (
    <g transform={place}>
      <rect x={2} y={5} width={56} height={73} rx={9} fill="var(--tile-side)" />
      <rect x={2} y={2} width={56} height={73} rx={9} fill={faceDown ? "var(--tile-back)" : "var(--tile-face)"} stroke="var(--tile-edge)" strokeWidth={1.5} />
      {faceDown ? (
        <rect x={10} y={10} width={40} height={57} rx={6} fill="none" stroke="var(--tile-back-line)" strokeWidth={2} strokeDasharray="4 4" />
      ) : (
        <>
          <Face t={t} />
          {t.suit !== "z" && t.suit !== "m" ? (
            <text x={9} y={15} fontSize={10} fontWeight={700} fontFamily="inherit" fill={INK.dark}>{t.num}</text>
          ) : null}
          {t.red ? <circle cx={50} cy={11} r={4} fill={INK.red} /> : null}
        </>
      )}
      {highlight ? <rect x={0.75} y={0.75} width={58.5} height={76.5} rx={10} fill="none" stroke="var(--focus)" strokeWidth={3} /> : null}
    </g>
  );

  return (
    <svg
      viewBox={`0 0 ${vw} ${vh}`}
      width={sideways ? h : w}
      height={sideways ? w : h}
      {...(decorative ? { "aria-hidden": true } : { role: "img", "aria-label": label })}
      data-tile={faceDown ? "back" : `${t.num}${t.suit}`}
      focusable="false"
    >
      {body}
    </svg>
  );
}
