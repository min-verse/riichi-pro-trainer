import { notFound } from "next/navigation";
import { LessonPlayer } from "@/components/LessonPlayer";
import type { Lesson, LessonSummary, Question } from "@/lib/api";
import { apiGet } from "@/lib/server-api";

export const dynamic = "force-dynamic";

export default async function LessonPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  let lesson: Lesson | null;
  let all: LessonSummary[] | null;
  let qs: Question[] | null;
  try {
    lesson = await apiGet<Lesson>(`/api/lessons/${encodeURIComponent(id)}`);
    if (!lesson) lesson = null;
    [all, qs] = lesson
      ? await Promise.all([
          apiGet<LessonSummary[]>("/api/lessons"),
          apiGet<Question[]>(`/api/questions?topic=${encodeURIComponent(lesson.topic)}`),
        ])
      : [null, null];
  } catch {
    return <p role="alert">The lesson could not be loaded. Please check your connection and try again.</p>;
  }
  if (!lesson) notFound(); // outside the try block: notFound works by throwing
  const questions = Object.fromEntries((qs ?? []).map((q) => [q.id, q]));
  return <LessonPlayer lesson={lesson} questions={questions} all={all ?? []} />;
}
