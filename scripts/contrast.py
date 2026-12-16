#!/usr/bin/env python3
"""Checks the color pairs used in web/app/globals.css against WCAG 2.2 AA.

Run:  python3 scripts/contrast.py        (exit code 1 if any pair fails)

Text needs 4.5:1 (3:1 for large text). Borders and icons that identify a
control, and focus rings, need 3:1 (WCAG 1.4.11). The pairs below are the ones
actually drawn; each is checked in light and in dark mode.
"""
import re, sys, pathlib

css = (pathlib.Path(__file__).resolve().parent.parent / "web/app/globals.css").read_text()

def block(selector_regex):
    m = re.search(selector_regex + r"\s*\{(.*?)\}", css, re.S | re.M)
    return dict(re.findall(r"(--[\w-]+):\s*(#[0-9a-fA-F]{6})", m.group(1))) if m else {}

light = block(r"^:root")
# Every color theme in globals.css. Light-kind themes draw a white-ish halo; dark-kind themes a yellow ring.
THEMES = {"light": "light", "peach": "light", "dark": "dark", "pink": "dark", "purple": "dark", "blue": "dark"}
palettes = {"light": light}
for t in THEMES:
    if t != "light":
        palettes[t] = {**light, **block(r':root\[data-theme="%s"\]' % t)}
dark = palettes["dark"]
# The system-preference block repeats the dark values; make sure it agrees with the explicit one.
m = re.search(r'@media \(prefers-color-scheme: dark\)\s*\{\s*:root:not\(\[data-theme\]\)\s*\{(.*?)\}', css, re.S)
sysdark = dict(re.findall(r"(--[\w-]+):\s*(#[0-9a-fA-F]{6})", m.group(1)))
bad_sync = [k for k, v in sysdark.items() if dark.get(k) != v]

def lum(h):
    r, g, b = (int(h[i:i + 2], 16) / 255 for i in (1, 3, 5))
    f = lambda c: c / 12.92 if c <= 0.03928 else ((c + 0.055) / 1.055) ** 2.4
    return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b)

def ratio(a, b):
    la, lb = sorted((lum(a), lum(b)), reverse=True)
    return (la + 0.05) / (lb + 0.05)

# (foreground, background, minimum, what it is[, only this mode]). Names starting with # are literal colors.
PAIRS = [
    ("--text", "--bg", 4.5, "body text"), ("--text", "--surface", 4.5, "text on cards"),
    ("--muted", "--bg", 4.5, "secondary text"), ("--muted", "--surface", 4.5, "secondary text on cards"),
    ("--accent", "--bg", 4.5, "links"), ("--accent", "--surface", 4.5, "links on cards"),
    ("--accent-text", "--accent", 4.5, "primary button text"),
    ("--text", "--surface", 4.5, "secondary button text"),
    ("--control", "--bg", 3.0, "input, button and choice borders on the page"),
    ("--control", "--surface", 3.0, "input, button and choice borders on cards"),
    ("--focus", "--bg", 3.0, "focus ring on the page"), ("--focus", "--surface", 3.0, "focus ring on cards"),
    ("--focus", "--halo", 3.0, "focus ring against its own halo (the ring is drawn between two halo bands)"),
    ("--halo", "--table", 3.0, "focus halo against the green table (light mode: the white halo is what separates the ring from the table)", "light"),
    ("--focus", "--table", 3.0, "focus ring against the green table (dark mode: the yellow ring itself)", "dark"),
    ("--accent", "--surface", 3.0, "selected choice border"),
    ("--ink-dark", "--tile-face", 4.5, "tile corner digits"), ("--ink-red", "--tile-face", 4.5, "red tile marks"),
    ("--ink-green", "--tile-face", 3.0, "green tile marks"), ("--ink-blue", "--tile-face", 3.0, "blue tile marks"),
    ("--tile-face", "--table", 3.0, "tile against the table"),
    ("#ffffff", "--table", 4.5, "text on the table"),
    ("--ok", "--surface", 4.5, "'Correct' text"), ("--bad", "--surface", 4.5, "'Not quite' text"),
    ("--ok", "--bg", 4.5, "'Correct' text on page"), ("--bad", "--bg", 4.5, "'Not quite' text on page"),
]

fails = 0
for name, pal in palettes.items():
    for fg, bg, need, what, *only in PAIRS:
        if only and only[0] != THEMES[name]:
            continue
        f = fg if fg.startswith("#") else pal.get(fg)
        b = bg if bg.startswith("#") else pal.get(bg)
        if f is None or b is None:
            print(f"MISSING  {name}: {fg} on {bg} ({what})"); fails += 1; continue
        r = ratio(f, b)
        ok = r >= need
        fails += not ok
        print(f"{'ok ' if ok else 'FAIL'}  {name:5}  {r:5.2f}:1 (need {need})  {what}  [{fg} {f} on {bg} {b}]")
if bad_sync:
    print("FAIL  the prefers-color-scheme block differs from the data-theme dark block for:", ", ".join(bad_sync)); fails += 1
print("\nAll pairs pass." if not fails else f"\n{fails} problem(s).")
sys.exit(1 if fails else 0)
