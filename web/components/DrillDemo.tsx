"use client";
import { useCallback, useEffect, useState } from "react";
import { fetchGameStateDrill, fetchHandDrill, type GameStateDrill, type HandDrill } from "@/lib/api";
import { removeOne } from "@/lib/tiles";
import { Hand } from "./Hand";

const WIND = { E: "East", S: "South", W: "West", N: "North" } as Record<string, string>;
const SEAT = ["East", "South", "West", "North"];

function HandDrillCard() {
  const [d, setD] = useState<HandDrill | null>(null);
  const [error, setError] = useState(false);
  const [show, setShow] = useState(false);

  const load = useCallback(() => {
    setShow(false);
    fetchHandDrill().then((x) => { setD(x); setError(false); }, () => setError(true));
  }, []);
  useEffect(load, [load]);

  if (error) return <p role="alert">Could not load a hand. Please check your connection and try again.</p>;
  if (!d) return <p>Loading a hand…</p>;
  const k = d.key;
  const flags = [d.riichi && "riichi", d.double_riichi && "double riichi", d.ippatsu && "ippatsu", d.haitei && "last tile tsumo",
    d.houtei && "last discard ron", d.rinshan && "after a quad", d.chankan && "robbing a quad"].filter(Boolean);
  const rest = removeOne(d.concealed, d.win_tile);
  return (
    <div>
      <div className="table">
        <Hand tiles={rest} winTile={d.win_tile} melds={d.melds} label="Hand without the winning tile" />
        <Hand tiles={d.dora_indicators} size="sm" label="Dora indicators" />
      </div>
      <p>
        Seat wind {WIND[d.seat_wind]}, round wind {WIND[d.round_wind]}, win by {d.tsumo ? "tsumo" : "ron"}
        {flags.length ? `, ${flags.join(", ")}` : ""}. {d.honba} honba, {d.riichi_sticks} riichi sticks.
      </p>
      <div className="row">
        <button type="button" className="btn" onClick={load}>New hand</button>
        <button type="button" className="btn secondary" aria-expanded={show} onClick={() => setShow(!show)}>
          {show ? "Hide answer" : "Show answer"}
        </button>
      </div>
      {show ? (
        <div role="region" aria-label="Answer key">
          <p>
            <strong>{k.limit ? k.limit : `${k.han} han ${k.fu} fu`}</strong>, pays {k.pay} (winner collects {k.total}).
          </p>
          <ul>
            {[...k.yaku.map((y) => `${y.name} (${y.han})`), ...k.yakuman, k.dora ? `dora ${k.dora}` : "", k.ura ? `ura dora ${k.ura}` : ""]
              .filter(Boolean).map((x) => <li key={x}>{x}</li>)}
          </ul>
        </div>
      ) : null}
    </div>
  );
}

function GameStateCard() {
  const [d, setD] = useState<GameStateDrill | null>(null);
  const [exam, setExam] = useState(true);
  const [error, setError] = useState(false);

  useEffect(() => {
    let live = true;
    fetchGameStateDrill(exam).then((x) => { if (live) { setD(x); setError(false); } }, () => setError(true));
    return () => { live = false; };
  }, [exam]);
  const [tick, setTick] = useState(0);
  useEffect(() => {
    if (tick === 0) return;
    fetchGameStateDrill(exam).then(setD, () => setError(true));
  }, [tick, exam]);

  if (error) return <p role="alert">Could not load a game state. Please check your connection and try again.</p>;
  if (!d) return <p>Loading a game state…</p>;
  const seat = (p: number) => SEAT[(p - d.dealer + 4) % 4];
  return (
    <div>
      <p>
        {WIND[d.round_wind]} {d.hand_number}, {d.honba} honba, {d.riichi_sticks} riichi sticks. You are {seat(d.hero)}.
        Goal: {d.goal.kind === "placement" ? `finish ${d.goal.placement === 1 ? "1st" : `place ${d.goal.placement} or better`}` : "minimize uma loss"}.
      </p>
      <div className="table-scroll" tabIndex={0} role="region" aria-label="Scores before the hand (scrolls sideways)"><table className="data">
        <caption className="muted">Scores before the hand</caption>
        <thead><tr><th scope="col">Seat</th><th scope="col">Score</th></tr></thead>
        <tbody>
          {d.scores.map((s, p) => (
            <tr key={p}><th scope="row">{seat(p)}{p === d.hero ? " (you)" : ""}</th><td>{s.toLocaleString()}</td></tr>
          ))}
        </tbody>
      </table></div>
      <div className="table-scroll" tabIndex={0} role="region" aria-label="Smallest hand table (scrolls sideways)"><table className="data">
        <caption className="muted">Smallest hand that reaches the goal</caption>
        <thead><tr><th scope="col">Way to win</th><th scope="col">Hand</th><th scope="col">Pays</th></tr></thead>
        <tbody>
          {d.needs.map((n, i) => (
            <tr key={i}>
              <th scope="row">{n.way === "tsumo" ? "Tsumo" : `Ron off ${seat(n.ron_from!)}`}</th>
              <td>{n.reachable ? n.hand : "not possible"}</td>
              <td>{n.pay ?? "—"}</td>
            </tr>
          ))}
        </tbody>
      </table></div>
      <div className="row">
        <button type="button" className="btn" onClick={() => setTick(tick + 1)}>New state</button>
        <label>
          <input type="checkbox" checked={exam} onChange={(e) => setExam(e.target.checked)} /> Exam setup (South 4, sole 1st, at most 60 fu)
        </label>
      </div>
    </div>
  );
}

export function DrillDemo() {
  return (
    <>
      <section className="card" aria-labelledby="hand-drill">
        <h2 id="hand-drill">A generated hand</h2>
        <HandDrillCard />
      </section>
      <section className="card" aria-labelledby="state-drill">
        <h2 id="state-drill">A generated game state</h2>
        <GameStateCard />
      </section>
    </>
  );
}
