"use client";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import type { Question } from "@/lib/api";
import { AREAS, availableCounts, MODE_LABELS, pickQuestions, type QuizMode } from "@/lib/quizPick";
import { advance, answer, currentId, startSession, untilReview, type QuizSession } from "@/lib/quizSession";
import { topicLabel } from "@/lib/stats";
import { useProgress } from "./ProgressProvider";
import { QuizQuestion } from "./QuizQuestion";

const COUNTS = [5, 10, 20];

/** The exam question-bank quiz: set up a run, answer, get a forced review after too many misses. */
export function QuizRunner() {
  const params = useSearchParams();
  const { progress, ready, recordAnswer, toggleMark } = useProgress();
  const [bank, setBank] = useState<Question[] | null>(null);
  const [error, setError] = useState(false);
  const [prefixes, setPrefixes] = useState<string[]>(() => params.get("topic")?.split(",").filter(Boolean) ?? AREAS.map((a) => a.prefix));
  const [mode, setMode] = useState<QuizMode>(() => (params.get("mode") as QuizMode) in MODE_LABELS ? (params.get("mode") as QuizMode) : "mixed");
  const [count, setCount] = useState(10);
  const [run, setRun] = useState<QuizSession | null>(null);
  const [autoStarted, setAutoStarted] = useState(false);

  useEffect(() => {
    fetch("/api/questions?topic=train", { cache: "no-store" })
      .then((r) => (r.ok ? (r.json() as Promise<Question[]>) : Promise.reject()))
      .then(setBank, () => setError(true));
  }, []);

  const byId = useMemo(() => new Map((bank ?? []).map((q) => [q.id, q])), [bank]);
  const counts = useMemo(() => (bank && ready ? availableCounts(bank, progress, prefixes) : null), [bank, ready, progress, prefixes]);

  function start() {
    if (!bank) return;
    setRun(startSession(pickQuestions(bank, progress, { prefixes, mode, count })));
  }
  // Links such as /quiz?topic=train.t4.honba&start=1 begin at once, after progress has loaded.
  useEffect(() => {
    if (!autoStarted && bank && ready && params.get("start") === "1") {
      setAutoStarted(true);
      start();
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bank, ready, autoStarted]);

  if (error) return <p role="alert">The questions could not be loaded. Please check your connection and try again.</p>;
  if (!bank || !ready) return <p>Loading questions…</p>;

  if (!run) {
    const toggle = (p: string) => setPrefixes((xs) => (xs.includes(p) ? xs.filter((x) => x !== p) : [...xs, p]));
    const custom = prefixes.filter((p) => !AREAS.some((a) => a.prefix === p));
    return (
      <form onSubmit={(e) => { e.preventDefault(); start(); }}>
        <fieldset className="setup">
          <legend>Question banks</legend>
          {AREAS.map((a) => (
            <label key={a.prefix} className="chip">
              <input type="checkbox" checked={prefixes.includes(a.prefix)} onChange={() => toggle(a.prefix)} /> {a.label}
            </label>
          ))}
          {custom.map((c) => (
            <label key={c} className="chip">
              <input type="checkbox" checked onChange={() => toggle(c)} /> {topicLabel(c)}
            </label>
          ))}
        </fieldset>
        <fieldset className="setup">
          <legend>Which questions?</legend>
          {(Object.keys(MODE_LABELS) as QuizMode[]).map((m) => (
            <label key={m} className="chip">
              <input type="radio" name="mode" checked={mode === m} onChange={() => setMode(m)} /> {MODE_LABELS[m]}
              {counts ? <span className="muted"> ({counts[m]})</span> : null}
            </label>
          ))}
        </fieldset>
        <fieldset className="setup">
          <legend>How many?</legend>
          {COUNTS.map((n) => (
            <label key={n} className="chip"><input type="radio" name="count" checked={count === n} onChange={() => setCount(n)} /> {n}</label>
          ))}
        </fieldset>
        <p className="muted">After 3 wrong answers you will go through a review pass of the questions you missed before the quiz carries on.</p>
        <p><button type="submit" className="btn" disabled={counts !== null && counts[mode] === 0}>Start quiz</button>
          {counts && counts[mode] === 0 ? <span className="muted"> No questions fit these choices yet.</span> : null}</p>
      </form>
    );
  }

  const id = currentId(run);
  const q = id ? byId.get(id) : undefined;

  if (run.phase === "summary" || !q) {
    const missed = run.allMissed.map((m) => byId.get(m)).filter((x): x is Question => !!x);
    return (
      <section aria-label="Quiz summary" className="card">
        <h2>Quiz finished</h2>
        <p><strong>{run.right} of {run.total}</strong> right on the first try{run.reviewPasses ? `, with ${run.reviewPasses} review pass${run.reviewPasses > 1 ? "es" : ""}` : ""}.</p>
        {missed.length ? (
          <>
            <h3 className="h3">Questions you missed</h3>
            <ul>{missed.map((m) => <li key={m.id}>{m.prompt} <span className="muted">({topicLabel(m.topic)})</span></li>)}</ul>
          </>
        ) : <p>No misses. Nice work.</p>}
        <div className="row">
          <button type="button" className="btn" onClick={() => setRun(null)}>New quiz</button>
          <Link className="btn secondary" href="/progress">See my progress</Link>
        </div>
      </section>
    );
  }

  const reviewing = run.phase === "review";
  return (
    <div>
      {reviewing ? (
        <div className="card review-banner" role="region" aria-label="Review pass">
          <h2 className="h3">Review pass: question {run.reviewPos + 1} of {run.review.length}</h2>
          <p>You missed {run.review.length} questions. Answer each one correctly before the quiz carries on.</p>
        </div>
      ) : (
        <p className="muted" aria-live="polite">
          Question {run.pos + 1} of {run.ids.length}. {untilReview(run)} more wrong {untilReview(run) === 1 ? "answer" : "answers"} until a review pass.
        </p>
      )}
      <section className="card">
        <p className="muted">{topicLabel(q.topic)}</p>
        <QuizQuestion
          key={`${q.id}-${run.phase}-${run.reviewPos}-${run.pos}`}
          question={q}
          retry={reviewing}
          marked={!!progress.marked[q.id]}
          onToggleMark={() => toggleMark(q.id)}
          onAnswer={(choice, ok) => {
            recordAnswer(q.id, choice, ok, q.topic);
            setRun((s) => (s ? answer(s, ok) : s));
          }}
        />
        {run.answered ? (
          <p><button type="button" className="btn" onClick={() => setRun((s) => (s ? advance(s) : s))} autoFocus>
            {reviewing && run.reviewPos + 1 >= run.review.length ? "Finish review" : "Continue"}
          </button></p>
        ) : null}
      </section>
    </div>
  );
}
