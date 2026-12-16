import { LessonList } from "@/components/LessonList";
import type { LessonSummary } from "@/lib/api";
import { apiGet } from "@/lib/server-api";

export const dynamic = "force-dynamic";
export const metadata = { title: "Learn · Riichi Pro Trainer" };

export default async function LearnPage() {
  let lessons: LessonSummary[] | null = null;
  try {
    lessons = await apiGet<LessonSummary[]>("/api/lessons");
  } catch { /* shown below */ }
  return (
    <>
      <h1>Learn riichi mahjong</h1>
      <p>Start at the beginning. Each lesson unlocks when you finish the one before it.</p>
      {lessons ? <LessonList lessons={lessons} /> : <p role="alert">The lessons could not be loaded. Please check your connection and try again.</p>}
    </>
  );
}
