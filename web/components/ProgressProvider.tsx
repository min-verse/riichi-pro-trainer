"use client";
import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import { chooseProgressStore } from "@/lib/chooseStore";
import { emptyProgress, type Progress, type ProgressStore } from "@/lib/progress";

interface Ctx {
  progress: Progress;
  /** False until saved progress has been read; avoid showing "locked" before then. */
  ready: boolean;
  /** Where progress is kept: this browser, or the server (with a browser copy). */
  where: "browser" | "server" | "memory";
  recordAnswer(questionId: string, choiceId: string, correct: boolean, topic?: string): void;
  toggleMark(questionId: string): void;
  recordDrill(kind: string, correct: boolean): void;
  completeLesson(lessonId: string): void;
  reset(): void;
}

const ProgressContext = createContext<Ctx | null>(null);

/**
 * Holds the learner's progress for the whole app. `store` is where it is kept:
 * chosen from the server's setting (browser or server), or any ProgressStore passed in (tests pass a memory one).
 */
export function ProgressProvider({ children, store }: { children: React.ReactNode; store?: ProgressStore }) {
  // Created once on the client; useRef keeps the same store across renders.
  const storeRef = useRef<ProgressStore>(store ?? null!);
  const [progress, setProgress] = useState<Progress>(emptyProgress());
  const [ready, setReady] = useState(false);
  const [where, setWhere] = useState<Ctx["where"]>("browser");

  useEffect(() => {
    let live = true;
    (async () => {
      // The server's setting (see lib/chooseStore.ts) picks browser or server storage.
      storeRef.current ??= await chooseProgressStore();
      const p = await storeRef.current.load();
      if (live) { setWhere(storeRef.current.where); setProgress(p); setReady(true); }
    })();
    return () => { live = false; };
  }, []);

  const recordAnswer = useCallback((q: string, c: string, ok: boolean, topic?: string) => {
    storeRef.current.recordAnswer(q, c, ok, topic).then(setProgress);
  }, []);
  const toggleMark = useCallback((q: string) => { storeRef.current.toggleMark(q).then(setProgress); }, []);
  const recordDrill = useCallback((k: string, ok: boolean) => { storeRef.current.recordDrill(k, ok).then(setProgress); }, []);
  const completeLesson = useCallback((id: string) => { storeRef.current.completeLesson(id).then(setProgress); }, []);
  const reset = useCallback(() => { storeRef.current.reset().then(setProgress); }, []);

  const value = useMemo(() => ({ progress, ready, where, recordAnswer, toggleMark, recordDrill, completeLesson, reset }), [progress, ready, where, recordAnswer, toggleMark, recordDrill, completeLesson, reset]);
  return <ProgressContext.Provider value={value}>{children}</ProgressContext.Provider>;
}

export function useProgress(): Ctx {
  const c = useContext(ProgressContext);
  if (!c) throw new Error("useProgress must be used inside ProgressProvider");
  return c;
}
