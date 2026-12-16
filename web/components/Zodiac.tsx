"use client";
import { useEffect, useRef, useState } from "react";
import { cityLabel, type City } from "@/lib/cities";
import { buildRequest, dateRange, fetchChart, fetchSunSign, formatOffset, parseOffset, zoneOffset, type Chart, type Sign } from "@/lib/zodiac";
import { CityPicker } from "./CityPicker";
import { ZodiacResult, ZodiacSkeleton } from "./ZodiacResult";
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

/** Today's sign, the signs box and the birth form. Nothing typed here is saved. */
export function Zodiac() {
  const [date, setDate] = useState("");
  const [time, setTime] = useState("");
  const [cityText, setCityText] = useState("");
  const [city, setCity] = useState<City>();
  const [ownOffset, setOwnOffset] = useState(false);
  const [offset, setOffset] = useState("+00:00");
  const [chart, setChart] = useState<Chart>();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  // The details were edited after the signs on screen were worked out.
  const [stale, setStale] = useState(false);
  const heading = useRef<HTMLHeadingElement>(null);
  const latest = useRef(0);

  // Start the manual offset at this device's own (after mount, so server and browser HTML agree).
  useEffect(() => setOffset(formatOffset(-new Date().getTimezoneOffset())), []);

  // Move focus to the result, so keyboard and screen-reader users land on it.
  useEffect(() => { if (chart) heading.current?.focus(); }, [chart]);

  /** An answer on its way for details that have since been edited must not be shown. */
  function changed() {
    latest.current++;
    setStale(true);
    setError("");
    setBusy(false);
  }
  const edit = (set: (v: string) => void) => (e: { target: { value: string } }) => {
    set(e.target.value);
    changed();
  };

  const manual = ownOffset || !city;
  const resolved = city && date ? zoneOffset(city.zone, date, time) : undefined;

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const minutes = manual ? parseOffset(offset) : undefined;
    if (!date) return setError("Enter your birth date.");
    if (cityText.trim() && !city) return setError("Pick your city from the list, or clear the city box.");
    if (!manual && resolved === undefined) return setError("This browser does not know that city’s time zone. Set the UTC offset yourself.");
    if (minutes === null) return setError("Enter the UTC offset like +09:00 or -05:00, between -14:00 and +14:00.");
    const request = ++latest.current;
    setError("");
    setChart(undefined);
    setBusy(true);
    try {
      const result = await fetchChart(buildRequest(date, time, city, minutes));
      if (request === latest.current) {
        setChart(result);
        setStale(false);
      }
    } catch {
      if (request === latest.current) setError("Your chart could not be worked out just now. Please try again.");
    } finally {
      if (request === latest.current) setBusy(false);
    }
  }

  return (
    <>
      <Today />
      <section className="card" aria-labelledby="result-title" aria-busy={busy}>
        <h2 id="result-title" ref={heading} tabIndex={-1} className="h3">Your signs</h2>
        {chart ? (
          <>
            {stale && <p role="status"><strong>You have changed your details.</strong> Press “Show my signs” to update.</p>}
            <ZodiacResult chart={chart} />
            <h3 className="h3">Share</h3>
            <ZodiacShare chart={chart} />
          </>
        ) : (
          <ZodiacSkeleton busy={busy} />
        )}
      </section>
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
        </div>
        <CityPicker
          text={cityText}
          city={city}
          onText={(t) => { setCityText(t); setCity(undefined); changed(); }}
          onPick={(c) => { setCity(c); setCityText(cityLabel(c)); changed(); }}
        />
        {city && (
          <>
            {!ownOffset && (
              <p className="muted">
                Time zone: {city.zone}
                {resolved !== undefined && <>, UTC{formatOffset(resolved)} on your birth date</>}
              </p>
            )}
            <label className="chip">
              <input type="checkbox" checked={ownOffset} onChange={(e) => {
                // Start from the zone's own answer, so only a correction needs typing.
                if (e.target.checked && resolved !== undefined) setOffset(formatOffset(resolved));
                setOwnOffset(e.target.checked);
                changed();
              }} />
              Set the UTC offset myself
            </label>
          </>
        )}
        {manual && (
          <div className="row fields">
            <label>
              UTC offset where you were born
              <input type="text" inputMode="text" autoComplete="off" value={offset} onChange={edit(setOffset)} aria-describedby="offset-help" />
            </label>
          </div>
        )}
        <p className="muted">
          Without a time, you get the moon signs for that whole day and no rising sign. The rising sign also needs a city.
          {manual && <span id="offset-help"> Write the offset like +09:00 or -05:00, remembering summer time.{!city && " It starts as this device’s."}</span>}
        </p>
        <p className="bad" role="alert">{error}</p>
        <button type="submit" className="btn" disabled={busy}>{busy ? "Reading the wall…" : "Show my signs"}</button>
      </form>
    </>
  );
}
