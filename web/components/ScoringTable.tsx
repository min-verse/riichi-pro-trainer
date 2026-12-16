"use client";
import { useEffect, useState } from "react";
import { fetchScoringTable, type TableRow } from "@/lib/api";
import { handLabel } from "@/lib/train";

/** The whole scoring table: every han/fu with its four payments (exam format). */
export function ScoringTable({ highlight }: { highlight?: { han: number; fu: number } }) {
  const [rows, setRows] = useState<TableRow[] | null>(null);
  useEffect(() => { fetchScoringTable().then(setRows, () => setRows(null)); }, []);
  if (!rows) return <p>Loading the table…</p>;
  const cell = (s: string) => (s === "" ? "–" : s);
  return (
    <div className="table-scroll" tabIndex={0} role="region" aria-label="Scoring table (scrolls sideways)">
      <table className="data">
        <caption className="muted">Payments before honba and riichi sticks. “–” means that hand cannot occur that way.</caption>
        <thead>
          <tr>
            <th scope="col">Hand</th><th scope="col">Base</th>
            <th scope="col">Non-dealer ron</th><th scope="col">Non-dealer tsumo</th>
            <th scope="col">Dealer ron</th><th scope="col">Dealer tsumo</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={`${r.han}-${r.fu}`} className={highlight && highlight.han === r.han && highlight.fu === r.fu ? "hl" : undefined}>
              <th scope="row">{handLabel(r)}</th><td>{r.base}</td>
              <td>{cell(r.non_dealer_ron)}</td><td>{cell(r.non_dealer_tsumo)}</td>
              <td>{cell(r.dealer_ron)}</td><td>{cell(r.dealer_tsumo)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
