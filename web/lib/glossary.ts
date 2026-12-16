// Searching and grouping the glossary.
import type { GlossaryTerm } from "./api";

export const termAnchor = (id: string) => `term-${id}`;

/** Does the term match every word typed (in its name, aliases, native name or definition)? */
export function matchesQuery(t: GlossaryTerm, query: string): boolean {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return true;
  const hay = [t.term, t.native ?? "", ...(t.aliases ?? []), t.definition].join(" ").toLowerCase();
  return words.every((w) => hay.includes(w));
}

/** First letter used for the A-Z index: terms starting with a digit or symbol go under "#". */
export function indexLetter(term: string): string {
  const c = term.trim()[0]?.toUpperCase() ?? "#";
  return c >= "A" && c <= "Z" ? c : "#";
}

export interface Section { letter: string; terms: GlossaryTerm[] }

export function groupByLetter(terms: GlossaryTerm[]): Section[] {
  const sorted = [...terms].sort((a, b) => a.term.localeCompare(b.term, "en", { sensitivity: "base" }));
  const out: Section[] = [];
  for (const t of sorted) {
    const l = indexLetter(t.term);
    const last = out[out.length - 1];
    if (last && last.letter === l) last.terms.push(t);
    else out.push({ letter: l, terms: [t] });
  }
  return out;
}

/** Why a term carries a warning: an unconfirmed rule, or a community word WRC does not use. */
export function termNote(t: GlossaryTerm): string | null {
  if (t.source.kind === "original" && t.needs_review) return "Community term, not from the WRC rules. Under review.";
  if (t.needs_review) return "Not fully confirmed yet. Under review.";
  return null;
}
