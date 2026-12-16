// Learner progress and where it is kept.
//
// All reads and writes go through the ProgressStore interface. Today the only
// implementation keeps data in the browser (localStorage). A database, a
// hosted store or a per-user account can be added later by writing another
// class that implements the same interface; no component needs to change.
// Methods are async for that reason: a remote store cannot answer at once.

export interface QuestionRecord {
  attempts: number;
  right: number; // how many of the attempts were right
  correct: boolean; // has ever been answered correctly
  firstTry: boolean; // the first attempt was right
  lastCorrect: boolean; // the latest attempt was right
  lastChoice: string;
  topic: string; // e.g. "train.t4.honba"; "" if unknown (saved by an older version)
}

/** Right and wrong counts for a drill kind, e.g. "scoring" or "waits:chinitsu". */
export interface DrillStats {
  attempts: number;
  right: number;
}

export interface Progress {
  version: 2;
  lessons: Record<string, { completedAt: string }>;
  questions: Record<string, QuestionRecord>;
  /** Questions the learner marked to come back to. */
  marked: Record<string, true>;
  drills: Record<string, DrillStats>;
}

export const emptyProgress = (): Progress => ({ version: 2, lessons: {}, questions: {}, marked: {}, drills: {} });

export interface ProgressStore {
  /** Where the data lives, so the progress page can say so honestly. */
  readonly where: "browser" | "server" | "memory";
  load(): Promise<Progress>;
  recordAnswer(questionId: string, choiceId: string, correct: boolean, topic?: string): Promise<Progress>;
  completeLesson(lessonId: string): Promise<Progress>;
  /** Marks the question for review, or removes the mark if it is already there. */
  toggleMark(questionId: string): Promise<Progress>;
  recordDrill(kind: string, correct: boolean): Promise<Progress>;
  reset(): Promise<Progress>;
}

/** A store that can also take a whole snapshot (used by ApiProgressStore to keep a local copy). */
export interface SnapshotStore extends ProgressStore {
  save(p: Progress): Promise<void>;
}

/** The part of the Web Storage API we use, so tests can pass a fake. */
export interface KeyValueStorage {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem(key: string): void;
}

export const STORAGE_KEY = "riichi-pro-trainer:progress:v1";

/** Applies an answer to a progress snapshot. Pure, so every store can share it. */
export function withAnswer(p: Progress, questionId: string, choiceId: string, correct: boolean, topic = ""): Progress {
  const old = p.questions[questionId];
  const rec: QuestionRecord = {
    attempts: (old?.attempts ?? 0) + 1,
    right: (old?.right ?? 0) + (correct ? 1 : 0),
    correct: (old?.correct ?? false) || correct,
    firstTry: old ? old.firstTry : correct,
    lastCorrect: correct,
    lastChoice: choiceId,
    topic: topic || old?.topic || "",
  };
  return { ...p, questions: { ...p.questions, [questionId]: rec } };
}

export function withMarkToggled(p: Progress, questionId: string): Progress {
  const marked = { ...p.marked };
  if (marked[questionId]) delete marked[questionId];
  else marked[questionId] = true;
  return { ...p, marked };
}

export function withDrill(p: Progress, kind: string, correct: boolean): Progress {
  const old = p.drills[kind] ?? { attempts: 0, right: 0 };
  return { ...p, drills: { ...p.drills, [kind]: { attempts: old.attempts + 1, right: old.right + (correct ? 1 : 0) } } };
}

export function withLessonDone(p: Progress, lessonId: string, now = new Date()): Progress {
  if (p.lessons[lessonId]) return p;
  return { ...p, lessons: { ...p.lessons, [lessonId]: { completedAt: now.toISOString() } } };
}

/** Reads saved data defensively: anything unreadable or from an unknown version starts fresh. Version 1 data is upgraded. */
export function parseProgress(raw: string | null): Progress {
  if (!raw) return emptyProgress();
  try {
    const v = JSON.parse(raw);
    if (!v || typeof v.lessons !== "object" || typeof v.questions !== "object") return emptyProgress();
    if (v.version === 2) {
      return { version: 2, lessons: v.lessons ?? {}, questions: v.questions ?? {}, marked: v.marked ?? {}, drills: v.drills ?? {} };
    }
    if (v.version === 1) return upgradeV1(v);
  } catch {
    /* fall through */
  }
  return emptyProgress();
}

/** Version 1 kept no topic or right-count; estimate them so nothing already earned is lost. */
function upgradeV1(v: { lessons: Progress["lessons"]; questions: Record<string, { attempts: number; correct: boolean; firstTry: boolean; lastChoice: string }> }): Progress {
  const questions: Progress["questions"] = {};
  for (const [id, q] of Object.entries(v.questions)) {
    questions[id] = {
      attempts: q.attempts, right: q.correct ? 1 : 0, correct: q.correct, firstTry: q.firstTry,
      lastCorrect: q.correct, lastChoice: q.lastChoice, topic: id.startsWith("q-learn-") ? "learn" : "",
    };
  }
  return { version: 2, lessons: v.lessons, questions, marked: {}, drills: {} };
}

/** Keeps progress in the browser. It stays on this device and browser only. */
export class LocalStorageProgressStore implements SnapshotStore {
  readonly where = "browser" as const;
  constructor(private readonly storage: KeyValueStorage | null = typeof window === "undefined" ? null : safeLocalStorage()) {}

  private read(): Progress {
    return parseProgress(this.storage?.getItem(STORAGE_KEY) ?? null);
  }
  private write(p: Progress): Progress {
    try {
      this.storage?.setItem(STORAGE_KEY, JSON.stringify(p));
    } catch {
      /* storage full or blocked: progress then lasts only for this visit */
    }
    return p;
  }

  async load() { return this.read(); }
  async save(p: Progress) { this.write(p); }
  async recordAnswer(q: string, c: string, ok: boolean, topic?: string) { return this.write(withAnswer(this.read(), q, c, ok, topic)); }
  async completeLesson(id: string) { return this.write(withLessonDone(this.read(), id)); }
  async toggleMark(id: string) { return this.write(withMarkToggled(this.read(), id)); }
  async recordDrill(kind: string, ok: boolean) { return this.write(withDrill(this.read(), kind, ok)); }
  async reset() {
    try { this.storage?.removeItem(STORAGE_KEY); } catch { /* ignore */ }
    return emptyProgress();
  }
}

function safeLocalStorage(): KeyValueStorage | null {
  try {
    return window.localStorage; // can throw when storage is blocked
  } catch {
    return null;
  }
}

/** Progress that lives only in memory: for tests, and as a stand-in while a real store is built. */
export class MemoryProgressStore implements SnapshotStore {
  readonly where = "memory" as const;
  private p = emptyProgress();
  async load() { return this.p; }
  async save(p: Progress) { this.p = p; }
  async recordAnswer(q: string, c: string, ok: boolean, topic?: string) { return (this.p = withAnswer(this.p, q, c, ok, topic)); }
  async completeLesson(id: string) { return (this.p = withLessonDone(this.p, id)); }
  async toggleMark(id: string) { return (this.p = withMarkToggled(this.p, id)); }
  async recordDrill(kind: string, ok: boolean) { return (this.p = withDrill(this.p, kind, ok)); }
  async reset() { return (this.p = emptyProgress()); }
}

/**
 * Combines two copies of one learner's progress without losing anything either
 * has: used when the browser and the server disagree (for example after an
 * offline session). Lessons: either copy's completion counts (the earlier date
 * is kept). Questions and drills: the copy with more attempts wins. Marks: union.
 */
export function mergeProgress(a: Progress, b: Progress): Progress {
  const lessons = { ...a.lessons };
  for (const [id, v] of Object.entries(b.lessons)) {
    if (!lessons[id] || v.completedAt < lessons[id].completedAt) lessons[id] = v;
  }
  const questions = { ...a.questions };
  for (const [id, v] of Object.entries(b.questions)) {
    if (!questions[id] || v.attempts > questions[id].attempts) questions[id] = v;
  }
  const drills = { ...a.drills };
  for (const [k, v] of Object.entries(b.drills)) {
    if (!drills[k] || v.attempts > drills[k].attempts) drills[k] = v;
  }
  return { version: 2, lessons, questions, marked: { ...a.marked, ...b.marked }, drills };
}

export const isEmptyProgress = (p: Progress) =>
  Object.keys(p.lessons).length + Object.keys(p.questions).length + Object.keys(p.marked).length + Object.keys(p.drills).length === 0;
