import opentype from "opentype.js";
import { readdirSync, readFileSync, writeFileSync } from "node:fs";
const dir = "node_modules/@fontsource/noto-sans-jp/files/";
const want = "一二三四五六七八九萬東南西北發中";
const found = {};
for (const f of readdirSync(dir).filter((x) => x.endsWith("-500-normal.woff"))) {
  const buf = readFileSync(dir + f);
  const font = opentype.parse(buf.buffer.slice(buf.byteOffset, buf.byteOffset + buf.byteLength));
  for (const ch of want) {
    if (found[ch] || font.charToGlyphIndex(ch) === 0) continue;
    const g = font.charToGlyph(ch);
    const size = 100;
    const path = font.getPath(ch, 0, 0, size);
    const bb = path.getBoundingBox();
    found[ch] = { d: path.toPathData(1), x1: +bb.x1.toFixed(1), x2: +bb.x2.toFixed(1), y1: +bb.y1.toFixed(1), y2: +bb.y2.toFixed(1) };
  }
}
const missing = [...want].filter((c) => !found[c]);
console.log("missing:", missing.join("") || "none");
const out = `// Outlines of the characters printed on the characters suit and the honor tiles,
// drawn as paths so tiles look the same on every device (no CJK font needed) and
// a tile's only text is its accessible name. Generated from Noto Sans JP Medium
// (SIL Open Font License 1.1, https://fonts.google.com/noto) by scripts/gen-glyphs notes in docs/A11Y.md.
// Coordinates are for a 100-unit em with the baseline at y = 0 (y grows downward, so glyphs sit at negative y).
export interface Glyph { d: string; x1: number; x2: number; y1: number; y2: number }

export const GLYPHS: Record<string, Glyph> = ${JSON.stringify(found, null, 1)};
`;
writeFileSync("glyphs.ts", out);
console.log("bytes", out.length);
