"use client";
import { useEffect, useState } from "react";
import { cityLabel, loadCities, type City, type CityIndex } from "@/lib/cities";

/**
 * A combobox over the offline city list (WAI-ARIA combobox pattern): type, move
 * with the arrow keys, Enter picks, Escape closes. The text and the picked city
 * belong to the parent; typing again drops the pick.
 */
export function CityPicker({ text, city, onText, onPick }: {
  text: string;
  city: City | undefined;
  onText: (text: string) => void;
  onPick: (city: City) => void;
}) {
  const [index, setIndex] = useState<CityIndex>();
  const [failed, setFailed] = useState(false);
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const [results, setResults] = useState<City[]>([]);

  // Fetched when the box is first used, so other visitors don't download it.
  function load() {
    if (index) return;
    setFailed(false);
    loadCities().then(setIndex).catch(() => setFailed(true));
  }

  useEffect(() => {
    setResults(index && !city ? index.search(text) : []);
    setActive(0);
  }, [index, text, city]);

  const shown = open && results.length > 0;
  useEffect(() => {
    if (shown) document.getElementById(`city-option-${active}`)?.scrollIntoView({ block: "nearest" });
  }, [shown, active]);

  function pick(c: City) {
    onPick(c);
    setOpen(false);
  }

  function onKeyDown(e: React.KeyboardEvent) {
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      setOpen(true);
      if (shown) setActive((a) => (a + (e.key === "ArrowDown" ? 1 : results.length - 1)) % results.length);
    } else if (e.key === "Enter" && shown) {
      e.preventDefault(); // pick, don't submit the form
      pick(results[active]);
    } else if (e.key === "Escape") {
      if (shown) setOpen(false);
      else onText("");
    }
  }

  const status = failed
    ? "The city list could not be loaded. Set the UTC offset yourself below."
    : city ? `Selected ${cityLabel(city)}.`
    : text.trim().length < 2 ? ""
    : !index ? "Loading cities…"
    : results.length === 0 ? "No city found. Try a larger city nearby, or set the UTC offset yourself."
    : `${results.length} cities listed. Pick one.`;

  return (
    <div className="city-picker">
      <label htmlFor="city">Birth city (optional)</label>
      <input
        id="city"
        type="text"
        role="combobox"
        aria-expanded={shown}
        aria-controls="city-list"
        aria-autocomplete="list"
        aria-activedescendant={shown ? `city-option-${active}` : undefined}
        aria-describedby="city-status"
        autoComplete="off"
        spellCheck={false}
        placeholder="Start typing a city"
        value={text}
        onFocus={() => { load(); setOpen(true); }}
        onBlur={() => setOpen(false)}
        onChange={(e) => { load(); onText(e.target.value); setOpen(true); }}
        onKeyDown={onKeyDown}
      />
      <ul id="city-list" role="listbox" aria-label="Matching cities" className="city-list" hidden={!shown}>
        {results.map((c, i) => (
          <li
            key={`${cityLabel(c)} ${c.lat} ${c.lon}`}
            id={`city-option-${i}`}
            role="option"
            aria-selected={i === active}
            // Keep focus in the box, so the list does not close before the click lands.
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => pick(c)}
          >
            {cityLabel(c)}
          </li>
        ))}
      </ul>
      <p id="city-status" className="muted city-status" role="status">{status}</p>
    </div>
  );
}
