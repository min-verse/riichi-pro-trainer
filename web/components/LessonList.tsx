"use client";
import Link from "next/link";
import type { LessonSummary } from "@/lib/api";
import { groupByModule, lessonNumber, lessonStatus, nextLesson } from "@/lib/unlock";
import { useProgress } from "./ProgressProvider";
import { ProgressBar } from "./ProgressBar";

/** The Learn track: modules and lessons, each marked complete, open, or locked. */
export function LessonList({ lessons }: { lessons: LessonSummary[] }) {
  const { progress, ready, reset } = useProgress();
  const groups = groupByModule(lessons);
  const done = lessons.filter((l) => progress.lessons[l.id]).length;
  const next = ready ? nextLesson(lessons, progress) : null;

  return (
    <>
      <ProgressBar value={done} max={lessons.length} label={`Lessons complete: ${done} of ${lessons.length}`} />
      {next ? (
        <p>
          <Link className="btn" href={`/learn/${next.id}`}>{done === 0 ? "Start" : "Continue"}: {lessonNumber(next.id)} {next.title}</Link>
        </p>
      ) : ready && done === lessons.length ? <p><strong>You have finished every lesson.</strong></p> : null}

      {groups.map((g) => {
        const gDone = g.lessons.filter((l) => progress.lessons[l.id]).length;
        return (
          <section key={g.module} className="card" aria-labelledby={`m${g.module}`}>
            <h2 id={`m${g.module}`}>Module {g.module}: {g.title}</h2>
            <p className="muted">{gDone} of {g.lessons.length} complete</p>
            <ol className="lesson-list">
              {g.lessons.map((l) => {
                const st = ready ? lessonStatus(l, progress) : "available";
                const prereq = lessons.find((x) => x.id === l.unlocks_after);
                return (
                  <li key={l.id} className={`lesson-item ${st}`}>
                    {st === "locked" ? (
                      <span aria-disabled="true">
                        <span aria-hidden="true">🔒 </span>{lessonNumber(l.id)} {l.title}
                        <span className="muted"> (locked: finish {prereq ? lessonNumber(prereq.id) : "the previous lesson"} first)</span>
                      </span>
                    ) : (
                      <Link href={`/learn/${l.id}`}>
                        {st === "complete" ? <span aria-hidden="true">✓ </span> : null}
                        {lessonNumber(l.id)} {l.title}
                        {st === "complete" ? <span className="muted"> (complete)</span> : null}
                      </Link>
                    )}
                  </li>
                );
              })}
            </ol>
          </section>
        );
      })}

      <p>
        <button type="button" className="btn secondary" onClick={() => { if (confirm("Erase all saved progress in this browser?")) reset(); }}>
          Reset my progress
        </button>
      </p>
      <p className="muted">Your progress is saved in this browser only.</p>
    </>
  );
}
