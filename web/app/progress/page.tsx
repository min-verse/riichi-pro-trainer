import { ProgressOverview } from "@/components/ProgressOverview";

export const metadata = { title: "My progress · Riichi Pro Trainer" };

export default function ProgressPage() {
  return (
    <>
      <h1>My progress</h1>
      <ProgressOverview />
    </>
  );
}
