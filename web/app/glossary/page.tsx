import { GlossaryView } from "@/components/GlossaryView";
import type { GlossaryTerm } from "@/lib/api";
import { apiGet } from "@/lib/server-api";

export const dynamic = "force-dynamic";
export const metadata = { title: "Glossary · Riichi Pro Trainer" };

export default async function GlossaryPage() {
  let terms: GlossaryTerm[] | null = null;
  try {
    terms = await apiGet<GlossaryTerm[]>("/api/glossary");
  } catch { /* shown below */ }
  return (
    <>
      <h1>Glossary</h1>
      <p>Reference for the terms used in the lessons and drills. Quiz questions use these words without explaining them.</p>
      {terms ? <GlossaryView terms={terms} /> : <p role="alert">The glossary could not be loaded. Please check your connection and try again.</p>}
    </>
  );
}
