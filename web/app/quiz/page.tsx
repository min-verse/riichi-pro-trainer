import { Suspense } from "react";
import { QuizRunner } from "@/components/QuizRunner";

export const metadata = { title: "Quiz · Riichi Pro Trainer" };

export default function QuizPage() {
  return (
    <>
      <h1>Exam question quiz</h1>
      <p>Questions on waits, match rules, placement, defense, and push/fold. Mark any question to come back to it.</p>
      {/* useSearchParams needs a Suspense boundary when the page is built ahead of time */}
      <Suspense fallback={<p>Loading…</p>}><QuizRunner /></Suspense>
    </>
  );
}
