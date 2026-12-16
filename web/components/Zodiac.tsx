"use client";
import { useEffect, useRef, useState } from "react";
import { CITIES } from "@/lib/cities";
import { buildRequest, dateRange, fetchChart, fetchSunSign, formatOffset, parseOffset, type Chart, type Sign } from "@/lib/zodiac";
import { ZodiacResult } from "./ZodiacResult";
import { ZodiacShare } from "./ZodiacShare";

/** Which sign the sun is in today, by the visitor's own calendar. */
function Today() {
  const [today, setToday] = useState<{ label: string; sign?: Sign; failed?: boolean }>();
  useEffect(() => {
    const now = new Date();
    const label = now.toLocaleDateString("en-US", { month: "long", day: "numeric" });
    setToday({ label });
    fetchSunSign(now.getMonth() + 1, now.getDate())
      .then((sign) => setToday({ label, sign }))
      .catch(() => setToday({ label, failed: true }));
  }, []);
  return (
    <section className="card" aria-labelledby="today-title" aria-live="polite">
      <h2 id="today-title" className="h3">
        Today’s sign{today?.sign ? <>: <span className="zodiac-today">{today.sign.name}</span></> : null}
      </h2>
      {today?.sign ? (
        <>
          <p className="muted zodiac-meta">{today.label} · season runs {dateRange(today.sign)}</p>
          <p>{today.sign.core}</p>
        </>
      ) : (
        <p className="muted">{today?.failed ? "Today’s sign could not be loaded." : "Loading…"}</p>
      )}
    </section>
  );
}

/** The birth form and the result. Nothing typed here is saved. */
export function Zodiac() {
  const [date, setDate] = useState("");
  const [time, setTime] = useState("");
  const [cityId, setCityId] = useState("");
  const [offset, setOffset] = useState("+00:00");
  const [chart, setChart] = useState<Chart>();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const heading = useRef<HTMLHeadingElement>(null);
  const latest = useRef(0);

  // Start the manual offset at this device's own (after mount, so server and browser HTML agree).
  useEffect(() => setOffset(formatOffset(-new Date().getTimezoneOffset())), []);

  // Move focus to the result, so keyboard and screen-reader users land on it.
  useEffect(() => { if (chart) heading.current?.focus(); }, [chart]);

  /** An answer for details that have since been edited must not be shown. */
  const edit = (set: (v: string) => void) => (e: { target: { value: string } }) => {
    set(e.target.value);
    latest.current++;
    setChart(undefined);
    setError("");
    setBusy(false);
  };

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const city = CITIES.find((c) => c.id === cityId);
    const minutes = city ? 0 : parseOffset(offset);
    if (!date) return setError("Enter your birth date.");
    if (minutes === null) return setError("Enter the UTC offset like +09:00 or -05:00, between -14:00 and +14:00.");
    const request = ++latest.current;
    setError("");
    setChart(undefined);
    setBusy(true);
    try {
      const result = await fetchChart(buildRequest(date, time, city, minutes));
      if (request === latest.current) setChart(result);
    } catch {
      if (request === latest.current) setError("Your chart could not be worked out just now. Please try again.");
    } finally {
      if (request === latest.current) setBusy(false);
    }
  }

  return (
    <>
      <Today />
      <form className="card score-form" onSubmit={submit} noValidate aria-labelledby="form-title">
        <h2 id="form-title" className="h3">Your birth details</h2>
        <div className="row fields">
          <label>
            Birth date
            <input type="date" required min="1900-01-01" max="2099-12-31" autoComplete="off" value={date} onChange={edit(setDate)} />
          </label>
          <label>
            Birth time (optional)
            <input type="time" autoComplete="off" value={time} onChange={edit(setTime)} />
          </label>
          <label>
            Birth city (optional)
            <select value={cityId} onChange={edit(setCityId)}>
              <option value="">Not listed or not saying</option>
              {CITIES.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          </label>
          {!cityId && (
            <label>
              UTC offset where you were born
              <input type="text" inputMode="text" autoComplete="off" value={offset} onChange={edit(setOffset)} aria-describedby="offset-help" />
            </label>
          )}
        </div>
        <p className="muted">
          Without a time, you get the moon signs for that whole day and no rising sign. The rising sign also needs a city.
          {!cityId && <span id="offset-help"> The offset starts as this device’s: change it if you were born in another time zone, remembering summer time.</span>}
        </p>
        <p className="bad" role="alert">{error}</p>
        <button type="submit" className="btn" disabled={busy}>{busy ? "Reading the wall…" : "Show my signs"}</button>
      </form>
      {chart && (
        <section aria-labelledby="result-title">
          <h2 id="result-title" ref={heading} tabIndex={-1}>Your signs</h2>
          <ZodiacResult chart={chart} />
          <h2 className="h3">Share</h2>
          <ZodiacShare chart={chart} />
        </section>
      )}
    </>
  );
}
