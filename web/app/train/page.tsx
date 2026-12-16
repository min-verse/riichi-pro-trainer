import Link from "next/link";

export const metadata = { title: "Train · Riichi Pro Trainer" };

const DRILLS = [
  { href: "/train/waits", title: "Waits", text: "Pick every tile that completes a hand: simple, complex, and chinitsu waits." },
  { href: "/train/scoring", title: "Hand scoring", text: "Name the yaku, han, fu, and payment of a hand, then see the working." },
  { href: "/train/table", title: "Scoring table", text: "Memorize what each han and fu pays, for dealer and non-dealer, ron and tsumo." },
  { href: "/train/state", title: "Game states", text: "Given the scores, round, and honba, find the smallest hand that reaches a target placement." },
];

export default function TrainHome() {
  return (
    <>
      <h1>Train</h1>
      <p>Drills for the pro exam. Every answer is calculated for you and follows the WRC 2025 rules.</p>
      <ul className="card-grid">
        {DRILLS.map((d) => (
          <li key={d.href} className="card">
            <h2 className="h3"><Link href={d.href}>{d.title}</Link></h2>
            <p>{d.text}</p>
          </li>
        ))}
      </ul>
    </>
  );
}
