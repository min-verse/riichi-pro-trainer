"use client";
import { useEffect, useMemo, useState } from "react";
import type { GlossaryTerm } from "@/lib/api";
import { groupByLetter, matchesQuery, termAnchor, termNote } from "@/lib/glossary";
import { Hand } from "./Hand";

/** The glossary: search box, A-Z index and one entry per term. */
export function GlossaryView({ terms }: { terms: GlossaryTerm[] }) {
  const [query, setQuery] = useState("");
  const byId = useMemo(() => new Map(terms.map((t) => [t.id, t])), [terms]);
  const shown = useMemo(() => terms.filter((t) => matchesQuery(t, query)), [terms, query]);
  const sections = useMemo(() => groupByLetter(shown), [shown]);

  // A "see also" link to a term hidden by the search clears the search so the jump works.
  useEffect(() => {
    const onHash = () => {
      const id = location.hash.replace(/^#term-/, "");
      if (id && !shown.some((t) => t.id === id) && byId.has(id)) setQuery("");
    };
    window.addEventListener("hashchange", onHash);
    return () => window.removeEventListener("hashchange", onHash);
  }, [shown, byId]);
  useEffect(() => {
    if (query === "" && location.hash) document.getElementById(location.hash.slice(1))?.scrollIntoView();
  }, [query]);

  return (
    <>
      <div role="search" className="search">
        <label htmlFor="gloss-q"><strong>Search the glossary</strong></label>
        <input id="gloss-q" type="search" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="for example: dealer, 東, pao" autoComplete="off" />
        <p className="muted" aria-live="polite">{shown.length === terms.length ? `${terms.length} terms` : `${shown.length} of ${terms.length} terms`}</p>
      </div>
      {sections.length > 1 ? (
        <nav aria-label="Jump to letter" className="az">
          {sections.map((s) => <a key={s.letter} href={`#letter-${s.letter}`}>{s.letter}</a>)}
        </nav>
      ) : null}
      {sections.length === 0 ? <p role="status">No terms match “{query}”.</p> : null}
      {sections.map((s) => (
        <section key={s.letter} aria-labelledby={`letter-${s.letter}`}>
          <h2 id={`letter-${s.letter}`} className="letter">{s.letter}</h2>
          {s.terms.map((t) => {
            const note = termNote(t);
            const see = (t.see_also ?? []).map((id) => byId.get(id)).filter((x): x is GlossaryTerm => !!x);
            return (
              <article key={t.id} id={termAnchor(t.id)} className="term card">
                <h3 className="h3">
                  {t.term}
                  {t.native ? <span lang="ja" className="native"> {t.native}</span> : null}
                </h3>
                {t.aliases?.length ? <p className="muted">Also called: {t.aliases.join(", ")}</p> : null}
                <p>{t.definition}</p>
                {t.example_tiles ? <div className="table"><Hand tiles={t.example_tiles} size="sm" label={`Example tiles for ${t.term}`} /></div> : null}
                {note ? <p className="badge" role="note">{note}</p> : null}
                {see.length ? <p>See also: {see.map((x, i) => <span key={x.id}>{i ? ", " : ""}<a href={`#${termAnchor(x.id)}`}>{x.term}</a></span>)}</p> : null}
                <details className="muted">
                  <summary>Source</summary>
                  <p>{t.source.citation}{t.source.url ? <> (<a href={t.source.url}>link</a>)</> : null}</p>
                </details>
              </article>
            );
          })}
        </section>
      ))}
    </>
  );
}
