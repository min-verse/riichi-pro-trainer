"use client";
import Link from "next/link";
import { useMemo } from "react";
import type { Lesson, LessonSummary, Question } from "@/lib/api";
import { Markdown } from "@/lib/markdown";
import { lessonNumber, lessonStatus } from "@/lib/unlock";
import { useProgress } from "./ProgressProvider";
import { ProgressBar } from "./ProgressBar";
import { QuizQuestion } from "./QuizQuestion";
import { TilesStep } from "./TilesStep";

interface Props {
  lesson: Lesson;
  /** Every question the lesson's check steps refer to, by id. */
  questions: Record<string, Question>;
  /** The whole list, to find the lesson that must be finished first and the next one. */
  all: LessonSummary[];
}

export function LessonPlayer({ lesson, questions, all }: Props) {
  const { progress, ready, recordAnswer, completeLesson, toggleMark } = useProgress();
  const summary = all.find((l) => l.id === lesson.id)!;
  const status = lessonStatus(summary, progress);
  const checks = useMemo(() => lesson.steps.flatMap((s) => (s.type === "check" ? [s.question_id] : [])), [lesson]);
  const right = checks.filter((id) => progress.questions[id]?.correct).length;
  const next = all.find((l) => l.unlocks_after === lesson.id) ?? null;
  const before = all.find((l) => l.id === lesson.unlocks_after) ?? null;

  if (!ready) return <p>Loading your progress…</p>;

  if (status === "locked") {
    return (
      <div className="card" role="region" aria-label="Locked lesson">
        <h1>{lessonNumber(lesson.id)} {lesson.title}</h1>
        <p>This lesson is locked. Finish {before ? <Link href={`/learn/${before.id}`}>{lessonNumber(before.id)} {before.title}</Link> : "the previous lesson"} first.</p>
        <p><Link href="/learn">Back to all lessons</Link></p>
      </div>
    );
  }

  const allRight = right === checks.length;
  return (
    <article>
      <p className="muted"><Link href="/learn">← All lessons</Link></p>
      <h1>{lessonNumber(lesson.id)} {lesson.title}</h1>
      {lesson.needs_review ? <p className="badge" role="note">Some of this lesson is still being checked by the author.</p> : null}
      <ProgressBar value={right} max={checks.length} label={`Questions answered correctly: ${right} of ${checks.length}`} />

      {lesson.steps.map((step, i) => {
        switch (step.type) {
          case "text":
            return <section key={i} className="lesson-text"><Markdown text={step.markdown} /></section>;
          case "tiles":
            return <TilesStep key={i} step={step} />;
          case "check": {
            const q = questions[step.question_id];
            if (!q) return <p key={i} role="alert">Question {step.question_id} could not be loaded.</p>;
            return (
              <section key={i} className="card">
                <QuizQuestion question={q} saved={progress.questions[q.id]}
                  onAnswer={(choice, ok) => recordAnswer(q.id, choice, ok, q.topic)}
                  marked={!!progress.marked[q.id]} onToggleMark={() => toggleMark(q.id)} />
              </section>
            );
          }
        }
      })}

      <footer className="lesson-footer card">
        {status === "complete" ? (
          <p><strong>Lesson complete.</strong></p>
        ) : (
          <>
            <p className="muted">{allRight ? "All questions answered. Finish to unlock the next lesson." : "Answer every question correctly to finish this lesson."}</p>
            <button type="button" className="btn" disabled={!allRight} onClick={() => completeLesson(lesson.id)}>Finish lesson</button>
          </>
        )}
        {status === "complete" && next ? <p><Link className="btn" href={`/learn/${next.id}`}>Next: {lessonNumber(next.id)} {next.title} →</Link></p> : null}
        {status === "complete" && !next ? <p>That was the last lesson. <Link href="/learn">Back to all lessons</Link></p> : null}
      </footer>
    </article>
  );
}
