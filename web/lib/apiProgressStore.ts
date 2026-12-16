// Progress kept on the Go server, with a copy in the browser.
//
// This is the "server" implementation of ProgressStore. It does not replace
// browser storage, it sits on top of it:
//   - every change is applied in memory, written to the browser copy at once,
//     and sent to the server;
//   - if the server cannot be reached, nothing is lost: the browser copy has it
//     and the next change (or the next visit) sends it again;
//   - when both exist, load() merges them (see mergeProgress).
//
// WHO the progress belongs to is a random id this browser invents (see
// getClientId). That separates browsers; it is not a login. Replacing it with
// a real account later means changing the header sent in `headers()` (or using
// a cookie) and nothing else; see lib/auth.ts.
import {
  emptyProgress, isEmptyProgress, mergeProgress, parseProgress,
  withAnswer, withDrill, withLessonDone, withMarkToggled,
  type KeyValueStorage, type Progress, type SnapshotStore,
} from "./progress";

export const CLIENT_ID_KEY = "riichi-pro-trainer:client-id";
const CLIENT_ID_HEADER = "X-Client-Id";

/** This browser's anonymous id: created once, then kept. Matches the server's rule: 16-64 of A-Z a-z 0-9 _ - */
export function getClientId(storage: KeyValueStorage | null, random: () => string = defaultRandomId): string {
  try {
    const saved = storage?.getItem(CLIENT_ID_KEY);
    if (saved && /^[A-Za-z0-9_-]{16,64}$/.test(saved)) return saved;
  } catch { /* blocked storage: fall through */ }
  const id = random();
  try { storage?.setItem(CLIENT_ID_KEY, id); } catch { /* the id then lasts for this visit only */ }
  return id;
}

function defaultRandomId(): string {
  const c: Crypto = globalThis.crypto;
  if (typeof c.randomUUID === "function") return c.randomUUID();
  const bytes = new Uint8Array(16);
  c.getRandomValues(bytes);
  return Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
}

type Fetch = (input: string, init?: RequestInit) => Promise<Response>;

export class ApiProgressStore implements SnapshotStore {
  readonly where = "server" as const;
  private cache: Progress | null = null;
  // Changes are applied one at a time, in order, even if several are started together.
  private queue: Promise<unknown> = Promise.resolve();
  // Sending to the server happens in the background, also in order, so the screen
  // updates at once instead of waiting for the network.
  private sending: Promise<void> = Promise.resolve();

  constructor(
    private readonly local: SnapshotStore,
    private readonly clientId: string,
    private readonly fetcher: Fetch = (i, init) => fetch(i, init),
    private readonly base = "/api/progress",
  ) {}

  private headers(extra?: Record<string, string>) {
    return { [CLIENT_ID_HEADER]: this.clientId, ...extra };
  }

  /** The server's copy: Progress, null if none saved yet, or undefined if it could not be reached. */
  private async fetchRemote(): Promise<Progress | null | undefined> {
    try {
      const r = await this.fetcher(this.base, { headers: this.headers(), cache: "no-store" });
      if (r.status === 204 || r.status === 404) return null; // nothing saved yet
      if (!r.ok) return undefined;
      return parseProgress(await r.text());
    } catch {
      return undefined;
    }
  }

  /** Resolves when everything changed so far has been sent (or has failed; the browser copy keeps it). */
  flush(): Promise<void> { return this.sending; }

  private send(p: Progress): void {
    this.sending = this.sending.then(() => this.push(p));
  }

  private async push(p: Progress): Promise<void> {
    try {
      await this.fetcher(this.base, { method: "PUT", headers: this.headers({ "Content-Type": "application/json" }), body: JSON.stringify(p) });
    } catch { /* offline: the browser copy keeps it; the next change sends everything again */ }
  }

  private run<T>(job: () => Promise<T>): Promise<T> {
    const next = this.queue.then(job, job);
    this.queue = next.catch(() => undefined);
    return next;
  }

  private async ensureLoaded(): Promise<Progress> {
    if (this.cache) return this.cache;
    const [remote, local] = await Promise.all([this.fetchRemote(), this.local.load()]);
    const merged = remote ? mergeProgress(remote, local) : local;
    this.cache = merged;
    if (remote !== undefined && !isEmptyProgress(merged) && JSON.stringify(merged) !== JSON.stringify(remote)) await this.push(merged);
    await this.local.save(merged);
    return merged;
  }

  async load() { return this.run(() => this.ensureLoaded()); }

  async save(p: Progress) {
    await this.run(async () => { this.cache = p; await this.local.save(p); this.send(p); });
  }

  private change(fn: (p: Progress) => Progress): Promise<Progress> {
    return this.run(async () => {
      const next = fn(await this.ensureLoaded());
      this.cache = next;
      await this.local.save(next);
      this.send(next);
      return next;
    });
  }

  recordAnswer(q: string, c: string, ok: boolean, topic?: string) { return this.change((p) => withAnswer(p, q, c, ok, topic)); }
  completeLesson(id: string) { return this.change((p) => withLessonDone(p, id)); }
  toggleMark(id: string) { return this.change((p) => withMarkToggled(p, id)); }
  recordDrill(kind: string, ok: boolean) { return this.change((p) => withDrill(p, kind, ok)); }

  reset() {
    return this.run(async () => {
      this.cache = emptyProgress();
      await this.local.reset();
      this.sending = this.sending.then(async () => {
        try { await this.fetcher(this.base, { method: "DELETE", headers: this.headers() }); } catch { /* offline */ }
      });
      return this.cache;
    });
  }
}
