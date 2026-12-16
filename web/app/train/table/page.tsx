import Link from "next/link";
import { TableDrill } from "@/components/TableDrill";

export const metadata = { title: "Scoring table · Riichi Pro Trainer" };

export default function Page() {
  return (
    <>
      <p className="muted"><Link href="/train">← All drills</Link></p>
      <h1>Scoring table</h1>
      <p className="muted">Stuck? The <Link href="/reference">cheat sheets</Link> have the full table.</p>
      <TableDrill />
    </>
  );
}
