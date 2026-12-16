# Third-party assets

What is bundled, where it came from, and the license. Checked 2026-12-15. This is a record of what I read, not legal advice.

## Cheat sheets (`web/public/reference/`, shown at `/reference`)

| File | Sheet | Version printed on it |
|---|---|---|
| `score-v2.1-en.jpg` | Scoring table | v2.1-en, 2026-08 |
| `yakus-v2.2-en.jpg` | Yaku with example hands | v2.2-en, 2026-08 |
| `initiation-v2.1-en.jpg` | Beginner sheet | v2.1-en, 2026-08 |
| `ruler-v2.0-en.jpg` | Quick-reference strip | v2.0-en, 2026-08 |

- **Source:** <https://zes.sx/riichi> ("Riichi Help Sheets"). Downloaded from `https://zes.sx/riichi/doc/<name>.jpg`.
- **Credit printed on each sheet:** "Based on EMA RCR 2025 rules. Creation: axellegeyre.com / zessx. Translation: zessx."
- **License printed on each sheet:** **CC BY-SA 4.0** ([legal text](https://creativecommons.org/licenses/by-sa/4.0/)). The web page itself states no license; the sheets do, on their credits strips (I read all four images). If the author's terms change, re-check the source page.
- **What that asks of us:** give credit (done in each caption on `/reference`, with the source link and the license link), say if changes were made (none: the files are unmodified), and, if we **modify** a sheet, publish the modified version under CC BY-SA 4.0 as well. Showing the unmodified images inside the app is not a modification of the app's own code; if you want a legal opinion on how ShareAlike applies to your product, ask a lawyer.
- **Rules caveat:** the sheets follow the **EMA** 2025 rules. This app follows **WRC** 2025 (`RULES.md`). The kiriage cell (4 han 30 fu = mangan) agrees with `RULES.md` §4. I have **not** compared every cell or every yaku detail against the engine: that is a TODO in `REVIEW.md`. The page tells readers to follow the lessons if a sheet disagrees.

## Not bundled, on purpose

- **"Riichi Mahjong · Scoring" sheet** hosted on a Cloudinary account under "Longhorn Riichi" (`Yaku_Sheet_With_Calls_Back_tgmcaz.png`, by Aranlyde#8711, updated by hyperistic, v3 2023-09-13). Its own credits line says **CC BY-NC 4.0** (NonCommercial). Because this app is meant to be customer-facing and could be commercial, I did not copy it into the repo. Link to it only if you want it, and ask the author for permission before bundling.

## Fonts

- Nunito Variable (`@fontsource-variable/nunito`) and Noto Sans JP glyph outlines in `web/lib/glyphs.ts`: SIL Open Font License 1.1.

## Our own

- Tile artwork (`web/components/Tile.tsx`), the palette, and the placeholder logo are original. See `docs/BRANDING.md`.

## City list (Yaku Zodiac)

`web/public/data/cities.json` is built from [GeoNames](https://www.geonames.org) `cities15000` and `admin1CodesASCII` (downloaded 2026-12-16), licensed [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Changes: historical, abandoned, and destroyed places removed; only name, ASCII name, country, region, coordinates (rounded to 0.01°), and time zone kept. The credit is shown on the Zodiac page. Rebuild with `node scripts/build-cities.mjs <folder>` (steps in the script).
