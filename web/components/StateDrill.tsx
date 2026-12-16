"use client";
import { useEffect, useMemo, useState } from "react";
import { fetchGameStateDrill, fetchScoringTable, type GameStateDrill, type TableRow } from "@/lib/api";
import { goalText, gradeState, handLabel, placeWord, rowsFor, seatName, wayName } from "@/lib/train";
import { useSession } from "./useSession";

const ex = (n: number) => n.toLocaleString();
const sign = (x: number) => `${x >= 0 ? "+" : ""}${x.toFixed(1)}P`;

/** Game state: given the table, choose the smallest hand for each way of winning. */
export function StateDrill() {
  const [d, setD] = useState<GameStateDrill | null>(null);
  const [rows, setRows] = useState<TableRow[]>([]);
  const [exam, setExam] = useState(true);
  const [choice, setChoice] = useState<Record<number, string>>({});
  const [checked, setChecked] = useState(false);
  const [round, setRound] = useState(0);
  const [error, setError] = useState(false);
  const session = useSession();

  useEffect(() => { fetchScoringTable().then(setRows, () => setError(true)); }, []);
  useEffect(() => {
    let live = true;
    setD(null); setChoice({}); setChecked(false);
    fetchGameStateDrill(exam).then((x) => live && setD(x), () => live && setError(true));
    return () => { live = false; };
  }, [exam, round]);

  const byKey = useMemo(() => new Map(rows.map((r) => [`${r.han}-${r.fu}`, r])), [rows]);
  if (error) return <p role="alert">Could not load a game state. Please check your connection and try again.</p>;
  if (!d || rows.length === 0) return <p>Loading a game state…</p>;

  const heroDealer = d.hero === d.dealer;
  const pick = (i: number) => {
    const v = choice[i];
    return v === undefined ? null : v === "none" ? ("none" as const) : byKey.get(v) ?? null;
  };
  const results = d.needs.map((n, i) => gradeState(n, pick(i)));
  const allAnswered = d.needs.every((_, i) => choice[i] !== undefined);

  function check() {
    setChecked(true);
    session.record(results.every((r) => r.ok), "state");
  }

  return (
    <div>
      <label className="chip">
        <input type="checkbox" checked={exam} onChange={(e) => setExam(e.target.checked)} /> Exam setup (South 4, you are a non-dealer, sole 1st, at most 60 fu)
      </label>
      <p>
        <strong>{d.round_wind === "S" ? "South" : "East"} {d.hand_number}</strong>, {d.honba} honba, {d.riichi_sticks} riichi sticks on the table.
        You are <strong>{seatName(d, d.hero)}</strong>. {d.final_by_time_limit ? "The time limit has passed, so this is the last hand. " : "This is the last hand of the game. "}
        If you win, the game ends.
      </p>
      <div className="table-scroll" tabIndex={0} role="region" aria-label="Scores before the hand (scrolls sideways)"><table className="data">
        <caption className="muted">Scores before the hand</caption>
        <thead><tr><th scope="col">Seat</th><th scope="col">Score</th></tr></thead>
        <tbody>
          {d.scores.map((s, p) => (
            <tr key={p}><th scope="row">{seatName(d, p)}{p === d.hero ? " (you)" : ""}{p === d.dealer ? " – dealer" : ""}</th><td>{ex(s)}</td></tr>
          ))}
        </tbody>
      </table></div>
      <p>
        Scoring (WRC): start {ex(d.starting_points)}, return {ex(d.return_points)}, oka {d.oka}P, uma {d.uma.map((u) => sign(u)).join(" / ")} for 1st to 4th; tied players split the uma.
      </p>
      <p><strong>Goal:</strong> {goalText(d)}</p>

      <h2 className="h3">What is the smallest hand for each way of winning?</h2>
      <p className="muted">Pick the smallest hand that reaches the goal, or “cannot reach it”. A hand with different han and fu but the same value also counts as right.</p>
      <div className="needs">
        {d.needs.map((n, i) => (
          <div key={i} className="need">
            <label htmlFor={`need-${i}`}><strong>{wayName(d, n)}</strong></label>
            <select id={`need-${i}`} value={choice[i] ?? ""} disabled={checked} onChange={(e) => setChoice({ ...choice, [i]: e.target.value })}>
              <option value="" disabled>Choose…</option>
              <option value="none">Cannot reach the goal</option>
              {rowsFor(rows, heroDealer, n.way === "tsumo").map((r) => (
                <option key={`${r.han}-${r.fu}`} value={`${r.han}-${r.fu}`}>{handLabel(r)}</option>
              ))}
            </select>
            {checked ? <span className={results[i].ok ? "ok" : "bad"} role="status">{results[i].ok ? "✓ Right" : "✗ Not right"}</span> : null}
          </div>
        ))}
      </div>
      <div className="row">
        {!checked ? <button type="button" className="btn" onClick={check} disabled={!allAnswered}>Check answers</button>
          : <button type="button" className="btn" onClick={() => setRound((r) => r + 1)}>Next state</button>}
        <span className="muted" aria-live="polite">{session.text}</span>
      </div>

      {checked ? (
        <div className="card" role="region" aria-label="Solver breakdown">
          <h2 className="h3">The working</h2>
          <ol className="steps-list">
            <li><strong>Where you stand.</strong> If the game ended now you would be {placeWord(d.now.placement)} with {ex(d.scores[d.hero])} points (hanchan score {sign(d.now.hanchan)}).</li>
            <li><strong>What a win does.</strong> By ron the discarder pays the hand plus 300 per honba; by tsumo each player pays their share plus 100 per honba. You also collect all {d.riichi_sticks} riichi sticks ({ex(d.riichi_sticks * 1000)} points).</li>
            <li><strong>The smallest hand for each way:</strong>
              <div className="table-scroll" tabIndex={0} role="region" aria-label="Results table (scrolls sideways)"><table className="data">
                <thead><tr><th scope="col">Way to win</th><th scope="col">Smallest hand</th><th scope="col">Pays</th><th scope="col">You finish</th><th scope="col">Uma change</th></tr></thead>
                <tbody>
                  {d.needs.map((n, i) => (
                    <tr key={i}>
                      <th scope="row">{wayName(d, n)}</th>
                      <td>{n.reachable ? n.hand : "cannot reach the goal with any hand"}</td>
                      <td>{n.pay ?? "–"}</td>
                      <td>{n.reachable ? `${placeWord(n.placement_after!)} (${n.scores_after!.map(ex).join(" / ")})` : "–"}</td>
                      <td>{n.reachable ? sign(n.uma_delta) : "–"}</td>
                    </tr>
                  ))}
                </tbody>
              </table></div>
            </li>
            <li><strong>Why these are the smallest.</strong> We try every possible hand value from the smallest up and stop at the first one whose payment, with honba and sticks, reaches the goal. The “Pays” column is the exam-format score before honba and sticks.</li>
          </ol>
        </div>
      ) : null}
    </div>
  );
}
