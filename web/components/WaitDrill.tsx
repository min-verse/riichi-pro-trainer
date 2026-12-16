"use client";
import { useCallback, useEffect, useMemo, useState } from "react";
import { fetchWaitDrill, type WaitDrill as Drill, type WaitKind } from "@/lib/api";
import { parseTiles, tileName } from "@/lib/tiles";
import { gradeWaits, sortTiles, waitDigits } from "@/lib/train";
import { Hand } from "./Hand";
import { Tile } from "./Tile";
import { TilePicker, type PickState } from "./TilePicker";
import { useSession } from "./useSession";

const KINDS: { id: WaitKind; label: string }[] = [
  { id: "simple", label: "Simple (1–2 waits)" },
  { id: "complex", label: "Complex (3 or more waits)" },
  { id: "chinitsu", label: "Chinitsu (one suit)" },
];
const ALL = ["m", "p", "s"].flatMap((s) => [1, 2, 3, 4, 5, 6, 7, 8, 9].map((n) => `${n}${s}`)).concat([1, 2, 3, 4, 5, 6, 7].map((n) => `${n}z`));
/** One bullet per tile: the tile picture, then its name ("1 of characters"). */
function TileList({ codes }: { codes: string[] }) {
  return (
    <ul className="tile-list">
      {sortTiles(codes).map((c) => (
        <li key={c}>
          <Tile tile={c} size="sm" decorative />
          <span>{tileName(parseTiles(c)[0])}</span>
        </li>
      ))}
    </ul>
  );
}

/** Wait reading: pick every tile that completes the 13-tile hand. */
export function WaitDrill() {
  const [kind, setKind] = useState<WaitKind>("simple");
  const [drill, setDrill] = useState<Drill | null>(null);
  const [picked, setPicked] = useState<ReadonlySet<string>>(new Set());
  const [checked, setChecked] = useState(false);
  const [error, setError] = useState(false);
  const [round, setRound] = useState(0);
  const session = useSession();

  const load = useCallback(() => setRound((r) => r + 1), []);
  useEffect(() => {
    let live = true;
    setDrill(null); setPicked(new Set()); setChecked(false);
    fetchWaitDrill(kind).then((d) => { if (live) { setDrill(d); setError(false); } }, () => live && setError(true));
    return () => { live = false; };
  }, [kind, round]);

  const offered = useMemo(() => {
    if (!drill) return [];
    if (drill.kind !== "chinitsu") return ALL;
    const suit = drill.hand.replace(/[0-9]/g, "")[0]; // chinitsu hands are one suit
    return ALL.filter((c) => c.endsWith(suit));
  }, [drill]);

  if (error) return <p role="alert">Could not load a hand. Please check your connection and try again.</p>;
  const grade = drill && checked ? gradeWaits(picked, drill.waits) : null;
  const states: Record<string, PickState> = {};
  if (grade && drill) {
    for (const c of picked) states[c] = drill.waits.includes(c) ? "right" : "wrong";
    for (const m of grade.missed) states[m] = "missed";
  }

  function check() {
    if (!drill || picked.size === 0) return;
    setChecked(true);
    session.record(gradeWaits(picked, drill.waits).correct, `waits:${drill.kind}`);
  }
  function toggle(c: string) {
    setPicked((p) => { const n = new Set(p); if (n.has(c)) n.delete(c); else n.add(c); return n; });
  }

  return (
    <div>
      <div className="row" role="radiogroup" aria-label="Kind of hand">
        {KINDS.map((k) => (
          <label key={k.id} className="chip">
            <input type="radio" name="kind" checked={kind === k.id} onChange={() => setKind(k.id)} /> {k.label}
          </label>
        ))}
      </div>
      {!drill ? <p>Loading a hand…</p> : (
        <>
          <p>Which tiles complete this hand? Choose every one.</p>
          <div className="table"><Hand tiles={drill.hand} label="Your 13 tiles" /></div>
          <h2 className="h3">Choose the waiting tiles</h2>
          <TilePicker label="Tiles to choose from" tiles={offered} selected={picked} onToggle={toggle} states={states} disabled={checked} />
          <div className="row">
            {!checked
              ? <button type="button" className="btn" onClick={check} disabled={picked.size === 0}>Check answer</button>
              : <button type="button" className="btn" onClick={load}>Next hand</button>}
            <span className="muted" aria-live="polite">{session.text}</span>
          </div>
          <div role="status" aria-live="polite" className="feedback">
            {grade ? (
              <>
                {grade.correct ? <p className="ok"><strong>Correct.</strong></p> : (
                  <>
                    <p className="bad"><strong>Not quite.</strong></p>
                    {grade.missed.length ? <><p>You missed:</p><TileList codes={grade.missed} /></> : null}
                    {grade.wrong.length ? <><p>{grade.wrong.length === 1 ? "This tile does" : "These tiles do"} not complete the hand:</p><TileList codes={grade.wrong} /></> : null}
                  </>
                )}
                <p>The waits are:</p>
                <TileList codes={drill.waits} />
                {drill.kind === "chinitsu" ? <p>In the exam you write these as ascending digits: <strong>{waitDigits(drill.waits)}</strong>.</p> : null}
                {drill.four_copy.length ? (
                  <>
                    <p>Watch out: {drill.four_copy.length === 1 ? "this tile fits" : "these tiles fit"} the shape, but you already hold all four copies, so there is none left to win on. {drill.four_copy.length === 1 ? "It is" : "They are"} not a wait:</p>
                    <TileList codes={drill.four_copy} />
                  </>
                ) : null}
              </>
            ) : null}
          </div>
        </>
      )}
    </div>
  );
}
