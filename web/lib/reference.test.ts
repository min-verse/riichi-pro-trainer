import { existsSync, statSync, readFileSync } from "node:fs";
import path from "node:path";
import { describe, expect, test } from "vitest";
import { LICENSE, SHEETS, SOURCE_URL } from "./reference";
import { THEMES } from "../components/ThemePicker";
import { tileLabel } from "./tiles";

const dir = path.join(__dirname, "../public/reference");

describe("cheat sheets", () => {
  test.each(SHEETS)("$id: file exists, is a JPEG of the stated size, and has real alt text", (s) => {
    const file = path.join(dir, s.file);
    expect(existsSync(file)).toBe(true);
    expect(statSync(file).size).toBeGreaterThan(50_000);
    const b = readFileSync(file);
    expect([b[0], b[1]]).toEqual([0xff, 0xd8]); // JPEG signature
    // JPEG dimensions: find the start-of-frame marker (0xFFC0 or 0xFFC2) and read height, width.
    let i = 2, w = 0, h = 0;
    while (i < b.length) {
      if (b[i] !== 0xff) { i++; continue; }
      const m = b[i + 1];
      if (m === 0xc0 || m === 0xc2) { h = b.readUInt16BE(i + 5); w = b.readUInt16BE(i + 7); break; }
      i += 2 + b.readUInt16BE(i + 2);
    }
    expect({ w, h }).toEqual({ w: s.width, h: s.height });
    expect(s.alt.length).toBeGreaterThan(120);
  });

  test("the license and source are the ones printed on the sheets", () => {
    expect(LICENSE.name).toBe("CC BY-SA 4.0");
    expect(SOURCE_URL).toBe("https://zes.sx/riichi");
  });
});

describe("themes", () => {
  test("every picker option except 'system' has a CSS block and is checked by contrast.py", () => {
    const css = readFileSync(path.join(__dirname, "../app/globals.css"), "utf8");
    const py = readFileSync(path.join(__dirname, "../../scripts/contrast.py"), "utf8");
    for (const t of THEMES) {
      if (t.id === "system" || t.id === "light") continue;
      expect(css).toContain(`:root[data-theme="${t.id}"]`);
      expect(py).toContain(`"${t.id}"`);
    }
  });
});


describe("tileLabel", () => {
  test("uses the Japanese honor names", () => {
    expect(["1z","2z","3z","4z","5z","6z","7z"].map(tileLabel).map((s) => s.split(" ")[0])).toEqual(["ton","nan","shaa","pei","haku","hatsu","chun"]);
    expect(tileLabel("5p")).toBe("5p (5 of circles)");
  });
});
