import { useState } from "react";
import { useProgress } from "./ProgressProvider";

/** Counts answers in this visit, and saves each result under the drill kind (shown on the progress page). */
export function useSession() {
  const { recordDrill } = useProgress();
  const [right, setRight] = useState(0);
  const [total, setTotal] = useState(0);
  return {
    right,
    total,
    record(ok: boolean, kind: string) {
      recordDrill(kind, ok);
      setTotal((t) => t + 1);
      if (ok) setRight((r) => r + 1);
    },
    text: `This session: ${right} of ${total} right`,
  };
}
