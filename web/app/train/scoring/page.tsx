import Link from "next/link";
import { ScoringDrill } from "@/components/ScoringDrill";

export const metadata = { title: "Hand scoring · Riichi Pro Trainer" };

export default function Page() {
  return (
    <>
      <p className="muted"><Link href="/train">← All drills</Link></p>
      <h1>Hand scoring</h1>
      <ScoringDrill />
    </>
  );
}
