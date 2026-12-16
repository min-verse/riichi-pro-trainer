import Link from "next/link";

// The home page is plain static content: nothing here depends on the backend.
const SECTIONS = [
  { href: "/learn", title: "Learn", text: "Start from zero. Short, visual lessons build up from tiles and sets to scoring a whole game, one step at a time." },
  { href: "/train", title: "Train", text: "Drills for the WRC pro exam: waits, hand scoring, the scoring table, and game-state puzzles with worked answers." },
  { href: "/quiz", title: "Quiz", text: "Exam-style questions on waits, rules, placement strategy, and defense. Missed questions come back for review." },
  { href: "/reference", title: "Cheat sheets", text: "Printable one-page sheets for tiles, yaku, and the scoring table, to keep beside you while you practice." },
  { href: "/glossary", title: "Glossary", text: "Every riichi term in plain words, with the original Japanese and example tiles." },
  { href: "/zodiac", title: "Yaku Zodiac", text: "Just for fun: find your sun, moon, and rising yaku from your birth date." },
  { href: "/progress", title: "Progress", text: "See what you have finished, which topics need work, and the questions you marked for review." },
];

export default function Home() {
  return (
    <>
      <section className="hero" aria-labelledby="hero-title">
        <h1 id="hero-title">Learn riichi mahjong. Then train like a pro.</h1>
        <p className="lead">
          A friendly path from your first tile to exam-ready scoring, built on the WRC 2025 rules. Everything runs in your browser, and your progress is saved as you go.
        </p>
        <p className="row">
          <Link className="btn" href="/learn">Start learning →</Link>
          <Link className="btn secondary" href="/train">Go to training →</Link>
        </p>
      </section>
      <section aria-labelledby="inside">
        <h2 id="inside">What is inside</h2>
        <ul className="card-grid">
          {SECTIONS.map((s) => (
            <li key={s.href} className="card">
              <h3 className="h3"><Link href={s.href}>{s.title}</Link></h3>
              <p>{s.text}</p>
            </li>
          ))}
        </ul>
      </section>
    </>
  );
}
