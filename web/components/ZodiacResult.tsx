import { RISING_NOTE, dateRange, listOf, moonBlurb, risingBlurb, type Chart, type Sign } from "@/lib/zodiac";
import { ExampleHand } from "./ExampleHand";

function Heading({ label, name }: { label: string; name: string }) {
  return (
    <h3 className="h3 sign-name">
      <span className="muted zodiac-label">{label}</span> {name}
    </h3>
  );
}

function Slot({ label, sign, delay, children }: { label: string; sign: Sign; delay: number; children: React.ReactNode }) {
  return (
    <li className="sign-slot">
      <Heading label={label} name={sign.name} />
      <p className="muted zodiac-meta">{dateRange(sign)} · {sign.tier}</p>
      <p>{children}</p>
      {sign.example && <ExampleHand name={sign.name} example={sign.example} delay={delay} />}
    </li>
  );
}

/** The sun, moon, and rising signs, each with a hand that makes its yaku. */
export function ZodiacResult({ chart }: { chart: Chart }) {
  const range = chart.moon_range;
  return (
    <>
      <ul className="sign-list">
        <Slot label="Sun sign:" sign={chart.sun} delay={0}>{chart.sun.core}</Slot>
        {chart.moon && <Slot label="Moon sign:" sign={chart.moon.sign} delay={350}>{moonBlurb(chart.moon.sign)}</Slot>}
        {range && range.length > 0 && (
          <li className="sign-slot">
            <Heading label="Moon sign:" name={listOf(range.map((s) => s.name), "or")} />
            <p className="muted">
              {range.length === 1
                ? "The moon stayed in one sign all day, so you don’t need a birth time for this one."
                : "The moon changed signs during your birth day. With a birth time we can tell which one is yours."}
            </p>
            {range.map((s, i) => (
              <div key={s.id}>
                <p><strong>{s.name}.</strong> {moonBlurb(s)}</p>
                {s.example && <ExampleHand name={s.name} example={s.example} delay={350 + i * 200} />}
              </div>
            ))}
          </li>
        )}
        {chart.rising && <Slot label="Rising sign:" sign={chart.rising.sign} delay={700}>{risingBlurb(chart.rising.sign)}</Slot>}
      </ul>
      {chart.rising_unavailable && <p className="muted">{RISING_NOTE[chart.rising_unavailable]}</p>}
    </>
  );
}

/** What the signs box shows before there is a result: empty slots and blank tiles. */
export function ZodiacSkeleton({ busy }: { busy: boolean }) {
  return (
    <>
      <p className="muted">
        {busy ? "Reading the wall…" : "Fill in your birth details below and press “Show my signs”."}
      </p>
      <ul className={`sign-list skeleton${busy ? " busy" : ""}`} aria-hidden="true">
        {["Sun", "Moon", "Rising"].map((label) => (
          <li key={label} className="sign-slot">
            <span className="muted zodiac-label">{label}</span>
            <span className="skeleton-line" />
            <span className="skeleton-tiles">
              {Array.from({ length: 14 }, (_, i) => <span key={i} className="skeleton-tile" />)}
            </span>
          </li>
        ))}
      </ul>
    </>
  );
}
