"use client";
import { useId, useState } from "react";
import type { Question } from "@/lib/api";
import { Inline } from "@/lib/markdown";
import type { QuestionRecord } from "@/lib/progress";
import { Hand } from "./Hand";

export interface QuizQuestionProps {
  question: Question;
  /** What was saved before, so a question already answered shows as done. */
  saved?: QuestionRecord;
  /** Called each time the learner checks an answer. */
  onAnswer: (choiceId: string, correct: boolean) => void;
  /** False: one try only. A wrong answer shows the explanation at once (used in quizzes). Default true. */
  retry?: boolean;
  /** When given, shows a "Mark for review" toggle. */
  marked?: boolean;
  onToggleMark?: () => void;
}

/**
 * One multiple-choice question. Choices are native radio buttons, so arrow
 * keys, Tab and screen readers work. After "Check answer" the result is
 * announced; the explanation appears once the answer is right, or on request.
 */
export function QuizQuestion({ question: q, saved, onAnswer, retry = true, marked, onToggleMark }: QuizQuestionProps) {
  const name = useId();
  const [choice, setChoice] = useState<string | null>(saved?.correct ? q.correct : null);
  const [result, setResult] = useState<"right" | "wrong" | null>(saved?.correct ? "right" : null);
  const [showWhy, setShowWhy] = useState(false);

  const done = result === "right";
  const canRetry = retry;
  function check() {
    if (!choice) return;
    const ok = choice === q.correct;
    setResult(ok ? "right" : "wrong");
    onAnswer(choice, ok);
  }
  function tryAgain() {
    setChoice(null);
    setResult(null);
  }

  return (
    <fieldset className="quiz">
      <legend>{q.prompt}</legend>
      {q.prompt_tiles ? (
        <div className="table"><Hand tiles={q.prompt_tiles} label="Tiles for this question" /></div>
      ) : null}
      <div className="choices">
        {q.choices.map((c) => (
          <label key={c.id} className={`choice${done && c.id === q.correct ? " is-correct" : ""}${result === "wrong" && c.id === choice ? " is-wrong" : ""}`}>
            <input type="radio" name={name} value={c.id} checked={choice === c.id} disabled={done || result === "wrong"}
              onChange={() => setChoice(c.id)} />
            <span className="choice-body">
              {c.tiles ? <Hand tiles={c.tiles} size="sm" label={c.text} /> : null}
              <span><Inline text={c.text} /></span>
            </span>
          </label>
        ))}
      </div>
      <div role="status" aria-live="polite" className="feedback">
        {result === "right" ? <p className="ok"><strong>Correct.</strong></p> : null}
        {result === "wrong" ? <p className="bad"><strong>Not quite.</strong>{canRetry ? " Look again, or open the explanation." : ` The answer is ${q.choices.find((c) => c.id === q.correct)?.text ?? q.correct}.`}</p> : null}
        {done || (result === "wrong" && (showWhy || !canRetry)) ? <p className="why"><Inline text={q.explanation} /></p> : null}
      </div>
      <div className="row">
        {result === "wrong" && canRetry ? (
          <button type="button" className="btn" onClick={tryAgain}>Try again</button>
        ) : (
          // Stays in place after answering (disabled), so the buttons never jump.
          <button type="button" className="btn" onClick={check} disabled={!choice || done || result === "wrong"}>Check answer</button>
        )}
        {result === "wrong" && canRetry && !showWhy ? (
          <button type="button" className="btn secondary" onClick={() => setShowWhy(true)}>Show explanation</button>
        ) : null}
      </div>
      {onToggleMark ? (
        <button type="button" className="btn secondary mark" aria-pressed={!!marked} onClick={onToggleMark}>
          {marked ? "★ Marked for review" : "☆ Mark for review"}
        </button>
      ) : null}
    </fieldset>
  );
}
