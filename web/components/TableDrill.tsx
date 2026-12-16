"use client";
import { useEffect, useState } from "react";
import { fetchTableDrill, type TableDrill as Drill } from "@/lib/api";
import { handLabel, paymentMatches } from "@/lib/train";
import { ScoringTable } from "./ScoringTable";
import { useSession } from "./useSession";

/** Scoring table memorization: what does this han/fu pay? */
export function TableDrill() {
  const [d, setD] = useState<Drill | null>(null);
  const [input, setInput] = useState("");
  const [ok, setOk] = useState<boolean | null>(null);
  const [round, setRound] = useState(0);
  const [error, setError] = useState(false);
  const session = useSession();

  useEffect(() => {
    let live = true;
    setD(null); setInput(""); setOk(null);
    fetchTableDrill().then((x) => live && setD(x), () => live && setError(true));
    return () => { live = false; };
  }, [round]);

  if (error) return <p role="alert">Could not load a question. Please check your connection and try again.</p>;
  if (!d) return <p>Loading…</p>;
  const format = d.tsumo ? (d.dealer ? "2000 all" : "1300/2600") : "3900";
  function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!d) return;
    const right = paymentMatches(input, d.answer);
    setOk(right);
    session.record(right, "table");
  }
  return (
    <div>
      <form onSubmit={submit}>
        <p className="big">
          <strong>{handLabel(d)}</strong>, {d.dealer ? "dealer" : "non-dealer"}, win by {d.tsumo ? "tsumo" : "ron"}.
        </p>
        <div className="row fields">
          <label>Payment (for example {format})
            <input type="text" value={input} onChange={(e) => setInput(e.target.value)} placeholder={format} autoComplete="off" disabled={ok !== null} />
          </label>
          {ok === null ? <button type="submit" className="btn" disabled={input.trim() === ""}>Check</button>
            : <button type="button" className="btn" onClick={() => setRound((r) => r + 1)}>Next</button>}
        </div>
        <p className="muted" aria-live="polite">{session.text}</p>
      </form>
      <div role="status" aria-live="polite" className="feedback">
        {ok === true ? <p className="ok"><strong>Correct:</strong> {d.answer}.</p> : null}
        {ok === false ? <p className="bad"><strong>Not quite.</strong> The answer is {d.answer}.</p> : null}
        {ok !== null ? <p>Base points {d.base.toLocaleString()}. {d.tsumo ? (d.dealer ? "Each opponent pays base × 2." : "The dealer pays base × 2, each other player base × 1.") : `The discarder pays base × ${d.dealer ? 6 : 4}.`} Payments are rounded up to the next 100.</p> : null}
      </div>
      <details className="study">
        <summary>Study the full table</summary>
        <ScoringTable highlight={ok !== null ? d : undefined} />
      </details>
    </div>
  );
}
