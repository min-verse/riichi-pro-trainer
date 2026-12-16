import Link from "next/link";
import { WaitDrill } from "@/components/WaitDrill";

export const metadata = { title: "Wait reading · Riichi Pro Trainer" };

export default function Page() {
  return (
    <>
      <p className="muted"><Link href="/train">← All drills</Link></p>
      <h1>Wait reading</h1>
      <WaitDrill />
    </>
  );
}
