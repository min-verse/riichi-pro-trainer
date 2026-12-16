"use client";
import { useEffect, useState } from "react";

/** The color themes. "system" means: follow the device's light/dark setting (no saved choice). */
export const THEMES = [
  { id: "system", label: "Match my device" },
  { id: "light", label: "Light" },
  { id: "peach", label: "Peach (beige, black text)" },
  { id: "dark", label: "Dark" },
  { id: "pink", label: "Dark pink" },
  { id: "purple", label: "Dark purple" },
  { id: "blue", label: "Dark blue" },
] as const;

type ThemeId = (typeof THEMES)[number]["id"];

/** A native select: it is keyboard and screen-reader friendly with no extra code. */
export function ThemePicker() {
  const [theme, setTheme] = useState<ThemeId>("system");

  useEffect(() => {
    const saved = document.documentElement.dataset.theme as ThemeId | undefined;
    if (saved && THEMES.some((t) => t.id === saved)) setTheme(saved);
  }, []);

  function choose(next: ThemeId) {
    setTheme(next);
    const root = document.documentElement;
    try {
      if (next === "system") {
        delete root.dataset.theme;
        localStorage.removeItem("theme");
      } else {
        root.dataset.theme = next;
        localStorage.setItem("theme", next);
      }
    } catch { /* storage may be blocked: the choice still applies for this visit */ }
  }

  return (
    <label className="theme-picker">
      Theme
      <select value={theme} onChange={(e) => choose(e.target.value as ThemeId)}>
        {THEMES.map((t) => <option key={t.id} value={t.id}>{t.label}</option>)}
      </select>
    </label>
  );
}
