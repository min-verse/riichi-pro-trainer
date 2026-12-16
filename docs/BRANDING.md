# Branding: logo and color themes

## Logo
The mark in the header is `web/components/Logo.tsx`: a **placeholder** (a tile with a ring). To use your own SVG:

1. Open `Logo.tsx` and replace everything inside `<svg …>` with your paths. Keep `viewBox` matching your artboard.
2. Paint with `currentColor` or the theme variables so it follows every theme: `var(--accent)`, `var(--text)`, `var(--surface)`, `var(--tile-face)`, `var(--ink-red)`. Hard-coded colors stay the same in every theme, which can fail contrast on some backgrounds. A logo with fixed brand colors should be checked on the lightest and darkest backgrounds.
3. Keep `aria-hidden="true"`: the site name beside it already says "Riichi Pro Trainer". If the logo is used alone somewhere, give it a `<title>` or an `aria-label`.
4. The browser-tab icon is separate: replace `web/app/icon.svg` (it is the same placeholder). Next.js serves it automatically. Add `web/app/apple-icon.png` (180×180) for iPhones if you want one.
5. A social-preview image can be added as `web/app/opengraph-image.png` (1200×630).

## Color themes
The header has a **Theme** menu (a native select, so it works by keyboard and screen reader): Match my device (default), Light, Peach (beige with black text), Dark, Dark pink, Dark purple, Dark blue. The choice is saved in this browser and applied before the page paints.

Each theme is one block of CSS variables in `web/app/globals.css` (`:root[data-theme="peach"]` and so on). **To change a color**, edit the value there and run `python3 scripts/contrast.py`: it checks 25 text, border, and focus-ring pairs in each of the six themes against WCAG 2.2 AA and fails if any pair is too weak. **To add a theme**: add a CSS block, add it to `THEMES` in `web/components/ThemePicker.tsx` and in `scripts/contrast.py`; a unit test fails if one of the three is missing.

The palettes are my own picks (peach: bg `#f8e9da`, surface `#fff5ec`, text `#111111`, accent `#a3401c`; dark pink, purple, and blue: deep backgrounds with a light tint of the same hue as the accent). Swap in your brand colors the same way. Tiles keep a light face in every theme so that tile colors always read the same.
