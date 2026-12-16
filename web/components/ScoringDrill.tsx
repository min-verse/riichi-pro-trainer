"use client";
import { useCallback, useEffect, useState } from "react";
import { fetchHandDrill, fetchYaku, type HandDrill, type YakuLists } from "@/lib/api";
import { removeOne, tileLabel } from "@/lib/tiles";
import { gradeScoring, isLimitHand, scoreSteps, WIND_NAME, type ScoringGrade } from "@/lib/train";
import { Hand } from "./Hand";
import { Steps } from "./Steps";
import { useSession } from "./useSession";

const FU = [20, 25, 30, 40, 50, 60, 70, 80, 90, 100, 110];
const mark = (ok: boolean) => (ok ? "✓ Right" : "✗ Not right");

/** Scoring: name the yaku, han, fu, and payment of a generated winning hand. */
export function ScoringDrill() {
  const [d, setD] = useState<HandDrill | null>(null);
  const [lists, setLists] = useState<YakuLists | null>(null);
  const [error, setError] = useState(false);
  const [yaku, setYaku] = useState<ReadonlySet<string>>(new Set());
  const [han, setHan] = useState("");
  const [fu, setFu] = useState("");
  const [pay, setPay] = useState("");
  const [grade, setGrade] = useState<ScoringGrade | null>(null);
  const [round, setRound] = useState(0);
  const session = useSession();

  useEffect(() => { fetchYaku().then(setLists, () => setError(true)); }, []);
  useEffect(() => {
    let live = true;
    setD(null); setGrade(null); setYaku(new Set()); setHan(""); setFu(""); setPay("");
    fetchHandDrill().then((x) => live && setD(x), () => live && setError(true));
    return () => { live = false; };
  }, [round]);
  const next = useCallback(() => setRound((r) => r + 1), []);

  if (error) return <p role="alert">Could not load a hand. Please check your connection and try again.</p>;
  if (!d || !lists) return <p>Loading a hand…</p>;

  const dealer = d.seat_wind === "E";
  const payFormat = d.tsumo ? (dealer ? "2000 all" : "1300/2600") : "3900";
  const flags = [d.riichi && "riichi", d.double_riichi && "double riichi", d.ippatsu && "ippatsu", d.haitei && "last tile from the wall (tsumo)",
    d.houtei && "last discard (ron)", d.rinshan && "win on a quad replacement tile", d.chankan && "robbing a quad"].filter(Boolean) as string[];

  function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!d) return;
    const g = gradeScoring(d, { yaku: [...yaku], han: han === "" ? null : Number(han), fu: fu === "" ? null : Number(fu), payment: pay });
    setGrade(g);
    session.record(g.all, "scoring");
  }
  const toggle = (name: string) => setYaku((p) => { const n = new Set(p); if (n.has(name)) n.delete(name); else n.add(name); return n; });
  const done = grade !== null;

  return (
    <div>
      <div className="table">
        <Hand tiles={removeOne(d.concealed, d.win_tile)} winTile={d.win_tile} winLabel={d.tsumo ? "Tsumo:" : "Ron:"} melds={d.melds} label="Hand without the winning tile" />
        <div className="dora-row">
          <Hand tiles={d.dora_indicators} size="sm" caption="Dora indicator:" label="Dora indicators" />
          {d.ura_indicators ? <Hand tiles={d.ura_indicators} size="sm" caption="Ura dora indicator:" label="Ura dora indicators" /> : null}
        </div>
      </div>
      <ul className="facts">
        <li>Your seat wind: <strong>{WIND_NAME[d.seat_wind]}</strong> {dealer ? "(you are the dealer)" : ""}</li>
        <li>Round wind: <strong>{WIND_NAME[d.round_wind]}</strong></li>
        <li>You win by <strong>{d.tsumo ? "tsumo" : "ron"}</strong> on <strong>{tileLabel(d.win_tile)}</strong></li>
        {flags.length ? <li>Also: {flags.join(", ")}</li> : null}
        <li>{d.honba} honba, {d.riichi_sticks} riichi sticks (do not include them in your payment)</li>
      </ul>

      <form onSubmit={submit} className="score-form">
        <fieldset disabled={done}>
          <legend>Which yaku does the hand have? (Dora are not yaku.)</legend>
          <div className="checks">
            {lists.yaku.map((n) => (
              <label key={n} className="chip"><input type="checkbox" checked={yaku.has(n)} onChange={() => toggle(n)} /> {n}</label>
            ))}
          </div>
          <details>
            <summary>Yakuman</summary>
            <div className="checks">
              {lists.yakuman.map((n) => (
                <label key={n} className="chip"><input type="checkbox" checked={yaku.has(n)} onChange={() => toggle(n)} /> {n}</label>
              ))}
            </div>
          </details>
        </fieldset>
        <div className="row fields">
          <label>Total han (with dora and ura dora)
            <input type="number" min={0} max={26} inputMode="numeric" value={han} onChange={(e) => setHan(e.target.value)} disabled={done} />
          </label>
          <label>Fu
            <select value={fu} onChange={(e) => setFu(e.target.value)} disabled={done}>
              <option value="">Choose…</option>
              {FU.map((f) => <option key={f} value={f}>{f}</option>)}
              <option value="0">Not needed (limit hand)</option>
            </select>
          </label>
          <label>Payment, exam format (for example {payFormat})
            <input type="text" value={pay} onChange={(e) => setPay(e.target.value)} placeholder={payFormat} autoComplete="off" disabled={done} />
          </label>
        </div>
        <div className="row submit-row">
          {!done ? <button type="submit" className="btn">Check answer</button> : <button type="button" className="btn" onClick={next}>Next hand</button>}
          <span className="muted" aria-live="polite">{session.text}</span>
        </div>
      </form>

      {grade ? (
        <div role="region" aria-label="Result" className="card">
          <p className={grade.all ? "ok" : "bad"}><strong>{grade.all ? "All correct." : "Not all correct."}</strong></p>
          <ul>
            <li>Yaku: {mark(grade.yaku.ok)}{grade.yaku.missed.length ? `. Missed: ${grade.yaku.missed.join(", ")}` : ""}{grade.yaku.extra.length ? `. Not in this hand: ${grade.yaku.extra.join(", ")}` : ""}</li>
            {d.key.yakuman.length === 0 ? <li>Han: {mark(grade.han)} (answer {d.key.han})</li> : null}
            {!isLimitHand(d) ? <li>Fu: {mark(grade.fu)} (answer {d.key.fu})</li> : null}
            <li>Payment: {mark(grade.payment)} (answer {d.key.pay})</li>
          </ul>
          <Steps steps={scoreSteps(d)} label="Step-by-step breakdown" />
        </div>
      ) : null}
    </div>
  );
}
