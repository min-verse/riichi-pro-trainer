"use client";
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import type { LessonSummary, Question } from "@/lib/api";
import { isWeak, topicLabel, topicStats, type TopicStat } from "@/lib/stats";
import { nextLesson, lessonNumber } from "@/lib/unlock";
import { useProgress } from "./ProgressProvider";
import { ProgressBar } from "./ProgressBar";

const DRILL_LABELS: Record<string, string> = {
  "waits:simple": "Waits: simple", "waits:complex": "Waits: complex", "waits:chinitsu": "Waits: chinitsu",
  scoring: "Hand scoring", table: "Scoring table", state: "Game states",
};
const pct = (x: number) => `${Math.round(x * 100)}%`;

function TopicTable({ stats, caption }: { stats: TopicStat[]; caption: string }) {
  if (stats.length === 0) return <p className="muted">Nothing answered yet.</p>;
  return (
    <div className="table-scroll" tabIndex={0} role="region" aria-label={`${caption} (scrolls sideways)`}>
      <table className="data">
        <caption className="table-title">{caption}</caption>
        <thead><tr><th scope="col">Topic</th><th scope="col">Questions tried</th><th scope="col">Attempts</th><th scope="col">Accuracy</th><th scope="col">Status</th></tr></thead>
        <tbody>
          {stats.map((s) => (
            <tr key={s.topic}>
              <th scope="row">{topicLabel(s.topic)}</th>
              <td>{s.questions}</td>
              <td>{s.attempts}</td>
              <td><progress value={s.right} max={Math.max(s.attempts, 1)} aria-label={`${topicLabel(s.topic)} accuracy`} /> {pct(s.accuracy)}</td>
              <td>
                {isWeak(s) ? <span className="badge weak">Weak</span> : s.attempts >= 3 ? <span className="badge">OK</span> : <span className="muted">too few answers</span>}
                {s.topic.startsWith("train.") ? <> <Link href={`/quiz?topic=${s.topic}&mode=mixed&start=1`}>Practice</Link></> : null}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

/** Everything saved about the learner, in one place. */
export function ProgressOverview() {
  const { progress, ready, where, toggleMark, reset } = useProgress();
  const [lessons, setLessons] = useState<LessonSummary[] | null>(null);
  const [questions, setQuestions] = useState<Question[] | null>(null);
  const [error, setError] = useState(false);

  useEffect(() => {
    Promise.all([
      fetch("/api/lessons").then((r) => (r.ok ? r.json() : Promise.reject())),
      fetch("/api/questions").then((r) => (r.ok ? r.json() : Promise.reject())),
    ]).then(([l, q]) => { setLessons(l); setQuestions(q); }, () => setError(true));
  }, []);

  const byId = useMemo(() => new Map((questions ?? []).map((q) => [q.id, q])), [questions]);
  if (error) return <p role="alert">Could not load the course content. Please check your connection and try again.</p>;
  if (!lessons || !questions || !ready) return <p>Loading your progress…</p>;

  const done = lessons.filter((l) => progress.lessons[l.id]).length;
  const next = nextLesson(lessons, progress);
  const trainQs = questions.filter((q) => q.topic.startsWith("train."));
  const tried = trainQs.filter((q) => progress.questions[q.id]).length;
  const trainAreas = topicStats(progress, 2, "train.");
  const trainTopics = topicStats(progress, 3, "train.");
  const learnModules = topicStats(progress, 2, "learn");
  const weak = trainTopics.filter(isWeak);
  const marked = Object.keys(progress.marked).map((id) => byId.get(id)).filter((q): q is Question => !!q);
  const drills = Object.entries(progress.drills).sort(([a], [b]) => a.localeCompare(b));
  const anything = done > 0 || Object.keys(progress.questions).length > 0 || drills.length > 0;

  return (
    <>
      {!anything ? <p>Nothing here yet. <Link href="/learn">Start the first lesson</Link> or <Link href="/quiz">try a quiz</Link>; your results will appear on this page.</p> : null}

      <section className="card" aria-labelledby="p-lessons">
        <h2 id="p-lessons">Lessons</h2>
        <ProgressBar value={done} max={lessons.length} label={`Lessons complete: ${done} of ${lessons.length}`} />
        {next ? <p><Link className="btn" href={`/learn/${next.id}`}>{done ? "Continue" : "Start"}: {lessonNumber(next.id)} {next.title}</Link></p> : <p><strong>All lessons complete.</strong></p>}
        <TopicTable stats={learnModules} caption="Lesson check questions by module" />
      </section>

      <section className="card" aria-labelledby="p-weak">
        <h2 id="p-weak">Weak topics</h2>
        {weak.length === 0
          ? <p>{trainTopics.length === 0 ? "Answer some quiz questions and your weak topics will show here." : "No weak topics. A topic counts as weak after 3 answers with under 70% right."}</p>
          : (
            <>
              <ul>{weak.map((s) => <li key={s.topic}><strong>{topicLabel(s.topic)}</strong>: {pct(s.accuracy)} right over {s.attempts} answers. <Link href={`/quiz?topic=${s.topic}&mode=mixed&start=1`}>Practice</Link></li>)}</ul>
              <p><Link className="btn" href="/quiz?mode=weak&start=1">Quiz my weak topics</Link></p>
            </>
          )}
      </section>

      <section className="card" aria-labelledby="p-bank">
        <h2 id="p-bank">Exam question bank</h2>
        <ProgressBar value={tried} max={trainQs.length} label={`Questions tried: ${tried} of ${trainQs.length}`} />
        <TopicTable stats={trainAreas} caption="By area" />
        <div className="table-gap"><TopicTable stats={trainTopics} caption="By topic" /></div>
        <p><Link className="btn secondary" href="/quiz?mode=new">Quiz new questions</Link></p>
      </section>

      <section className="card" aria-labelledby="p-drills">
        <h2 id="p-drills">Drills</h2>
        {drills.length === 0 ? <p>No drill answers yet. <Link href="/train">Open the drills</Link>.</p> : (
          <div className="table-scroll" tabIndex={0} role="region" aria-label="Drill results table (scrolls sideways)"><table className="data">
            <caption className="muted">Every drill answer you have given in this browser</caption>
            <thead><tr><th scope="col">Drill</th><th scope="col">Answered</th><th scope="col">Right</th><th scope="col">Accuracy</th></tr></thead>
            <tbody>
              {drills.map(([k, d]) => (
                <tr key={k}><th scope="row">{DRILL_LABELS[k] ?? k}</th><td>{d.attempts}</td><td>{d.right}</td><td>{pct(d.right / d.attempts)}</td></tr>
              ))}
            </tbody>
          </table></div>
        )}
      </section>

      <section className="card" aria-labelledby="p-marked">
        <h2 id="p-marked">Marked for review</h2>
        {marked.length === 0 ? <p>No marked questions. Use “Mark for review” on any question to collect it here.</p> : (
          <>
            <ul className="marked-list">
              {marked.map((q) => (
                <li key={q.id}>
                  <span>{q.prompt} <span className="muted">({topicLabel(q.topic)})</span></span>
                  <button type="button" className="btn secondary" onClick={() => toggleMark(q.id)} aria-label={`Remove mark from: ${q.prompt}`}>Unmark</button>
                </li>
              ))}
            </ul>
            <p><Link className="btn" href="/quiz?mode=marked&start=1">Quiz my marked questions</Link></p>
          </>
        )}
      </section>

      <p>
        <button type="button" className="btn secondary" onClick={() => { if (confirm("Erase all saved progress in this browser?")) reset(); }}>Reset my progress</button>
      </p>
      <p className="muted" data-testid="where">{where === "server" ? "Saved in this browser, with a temporary backup on our server that needs no account. The backup can be cleared when the app is updated, and there is no sign-in yet." : "Everything is saved in this browser only."}</p>
    </>
  );
}
