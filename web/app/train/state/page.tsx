import Link from "next/link";
import { StateDrill } from "@/components/StateDrill";

export const metadata = { title: "Game states · Riichi Pro Trainer" };

export default function Page() {
  return (
    <>
      <p className="muted"><Link href="/train">← All drills</Link></p>
      <h1>Game states</h1>
      <StateDrill />
    </>
  );
}
