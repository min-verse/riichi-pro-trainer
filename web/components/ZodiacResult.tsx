import { RISING_NOTE, dateRange, moonBlurb, risingBlurb, type Chart, type Sign } from "@/lib/zodiac";

function Card({ label, sign, children }: { label: string; sign: Sign; children: React.ReactNode }) {
  return (
    <li className="card">
      <h3 className="h3">
        <span className="muted zodiac-label">{label}</span> {sign.name}
      </h3>
      <p className="muted zodiac-meta">{dateRange(sign)} · {sign.tier}</p>
      {children}
    </li>
  );
}

/** The sun, moon and rising cards. */
export function ZodiacResult({ chart }: { chart: Chart }) {
  const range = chart.moon_range;
  return (
    <>
      <ul className="card-grid">
        <Card label="Sun sign:" sign={chart.sun}>
          <p>{chart.sun.core}</p>
        </Card>
        {chart.moon && (
          <Card label="Moon sign:" sign={chart.moon.sign}>
            <p>{moonBlurb(chart.moon.sign)}</p>
          </Card>
        )}
        {chart.rising && (
          <Card label="Rising sign:" sign={chart.rising.sign}>
            <p>{risingBlurb(chart.rising.sign)}</p>
          </Card>
        )}
      </ul>
      {range && range.length > 0 && (
        <section className="card" aria-label="Moon sign range">
          <h3 className="h3">
            <span className="muted zodiac-label">Moon sign:</span> {range.map((s) => s.name).join(" or ")}
          </h3>
          <p className="muted">
            {range.length === 1
              ? "The moon stayed in one sign all day, so you don’t need a birth time for this one."
              : "The moon changed signs during your birth day. With a birth time we can tell which one is yours."}
          </p>
          <ul className="steps-list">
            {range.map((s) => (
              <li key={s.id}><strong>{s.name}.</strong> {moonBlurb(s)}</li>
            ))}
          </ul>
        </section>
      )}
      {chart.rising_unavailable && <p className="muted">{RISING_NOTE[chart.rising_unavailable]}</p>}
    </>
  );
}
