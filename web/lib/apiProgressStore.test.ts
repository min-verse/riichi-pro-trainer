import { describe, expect, test } from "vitest";
import { ApiProgressStore, CLIENT_ID_KEY, getClientId } from "./apiProgressStore";
import { chooseProgressStore } from "./chooseStore";
import { emptyProgress, LocalStorageProgressStore, MemoryProgressStore, mergeProgress, withAnswer, withLessonDone, withMarkToggled, STORAGE_KEY, type KeyValueStorage } from "./progress";

class FakeStorage implements KeyValueStorage {
  m = new Map<string, string>();
  getItem(k: string) { return this.m.get(k) ?? null; }
  setItem(k: string, v: string) { this.m.set(k, v); }
  removeItem(k: string) { this.m.delete(k); }
}

/** A tiny in-memory copy of the Go server's /api/progress, keyed by X-Client-Id. */
function fakeServer(opts: { down?: boolean } = {}) {
  const db = new Map<string, string>();
  const calls: string[] = [];
  const fetcher = async (url: string, init?: RequestInit): Promise<Response> => {
    const method = init?.method ?? "GET";
    calls.push(method);
    if (opts.down) throw new TypeError("network down");
    if (url === "/api/health") return Response.json({ progress: { store: "file", auth: "client-id" } });
    const id = (init?.headers as Record<string, string>)["X-Client-Id"];
    if (!id) return new Response("{}", { status: 401 });
    if (method === "GET") return db.has(id) ? new Response(db.get(id)!) : new Response(null, { status: 204 });
    if (method === "PUT") { db.set(id, init!.body as string); return new Response(null, { status: 204 }); }
    db.delete(id); return new Response(null, { status: 204 });
  };
  return { db, calls, fetcher };
}

const at = (iso: string) => new Date(iso);

describe("client id", () => {
  test("is created once and reused; bad saved values are replaced", () => {
    const s = new FakeStorage();
    const a = getClientId(s, () => "abcdefghijklmnop");
    expect(a).toBe("abcdefghijklmnop");
    expect(getClientId(s, () => "zzzzzzzzzzzzzzzz")).toBe(a);
    s.setItem(CLIENT_ID_KEY, "bad id!");
    expect(getClientId(s, () => "newnewnewnewnewn")).toBe("newnewnewnewnewn");
    expect(getClientId(null, () => "no-storage-id-0001")).toBe("no-storage-id-0001");
  });
  test("the real generator makes ids the server accepts", () => {
    expect(getClientId(new FakeStorage())).toMatch(/^[A-Za-z0-9_-]{16,64}$/);
  });
});

describe("mergeProgress", () => {
  test("keeps everything from both copies", () => {
    let a = withLessonDone(emptyProgress(), "l1", at("2026-02-01"));
    a = withAnswer(a, "q1", "a", true, "t");
    let b = withLessonDone(emptyProgress(), "l1", at("2026-01-01"));
    b = withLessonDone(b, "l2", at("2026-03-01"));
    b = withAnswer(withAnswer(b, "q1", "a", false, "t"), "q1", "b", true, "t");
    b = withMarkToggled(b, "q9");
    const m = mergeProgress(a, b);
    expect(Object.keys(m.lessons).sort()).toEqual(["l1", "l2"]);
    expect(m.lessons.l1.completedAt).toBe("2026-01-01T00:00:00.000Z");
    expect(m.questions.q1.attempts).toBe(2);
    expect(m.marked).toEqual({ q9: true });
  });
});

describe("ApiProgressStore", () => {
  const make = (srv = fakeServer(), local = new MemoryProgressStore(), id = "browser-aaaaaaaaaaaa") => ({ srv, local, store: new ApiProgressStore(local, id, srv.fetcher) });

  test("changes reach the server and the browser copy", async () => {
    const { srv, local, store } = make();
    await store.recordAnswer("q1", "a", true, "train.t1");
    await store.completeLesson("l1");
    await store.flush();
    const remote = JSON.parse(srv.db.get("browser-aaaaaaaaaaaa")!);
    expect(remote.questions.q1.attempts).toBe(1);
    expect(Object.keys(remote.lessons)).toEqual(["l1"]);
    expect(JSON.stringify(await local.load())).toBe(JSON.stringify(remote));
  });
  test("a new browser with the same id gets the saved progress; another id does not", async () => {
    const first = make();
    await first.store.toggleMark("q7");
    await first.store.flush();
    const same = new ApiProgressStore(new MemoryProgressStore(), "browser-aaaaaaaaaaaa", first.srv.fetcher);
    expect((await same.load()).marked).toEqual({ q7: true });
    const other = new ApiProgressStore(new MemoryProgressStore(), "browser-bbbbbbbbbbbb", first.srv.fetcher);
    expect((await other.load()).marked).toEqual({});
  });
  test("existing browser progress is copied to an empty server on first load", async () => {
    const local = new MemoryProgressStore();
    await local.completeLesson("old-lesson");
    const { srv, store } = make(fakeServer(), local);
    expect(Object.keys((await store.load()).lessons)).toEqual(["old-lesson"]);
    expect(JSON.parse(srv.db.get("browser-aaaaaaaaaaaa")!).lessons["old-lesson"]).toBeDefined();
  });
  test("an unreachable server loses nothing, and the next visit sends it", async () => {
    const down = fakeServer({ down: true });
    const local = new MemoryProgressStore();
    const offline = new ApiProgressStore(local, "browser-aaaaaaaaaaaa", down.fetcher);
    await offline.recordAnswer("q1", "a", true, "t");
    await offline.completeLesson("l1");
    expect((await local.load()).questions.q1.attempts).toBe(1);
    const up = fakeServer();
    const back = new ApiProgressStore(local, "browser-aaaaaaaaaaaa", up.fetcher);
    expect(Object.keys((await back.load()).lessons)).toEqual(["l1"]);
    expect(JSON.parse(up.db.get("browser-aaaaaaaaaaaa")!).questions.q1).toBeDefined();
  });
  test("the screen is not held up by a slow server", async () => {
    let release!: () => void;
    const gate = new Promise<void>((r) => (release = r));
    const slow = async (url: string, init?: RequestInit) => {
      if (init?.method === "PUT") await gate;
      return fakeServer().fetcher(url, init);
    };
    const store = new ApiProgressStore(new MemoryProgressStore(), "browser-aaaaaaaaaaaa", slow);
    const p = await store.toggleMark("q1"); // resolves while the PUT is still waiting
    expect(p.marked).toEqual({ q1: true });
    release();
    await store.flush();
  });
  test("changes started together are applied in order, none lost", async () => {
    const { srv, store } = make();
    await Promise.all(Array.from({ length: 10 }, (_, i) => store.recordAnswer(`q${i}`, "a", true, "t")));
    await store.flush();
    expect(Object.keys(JSON.parse(srv.db.get("browser-aaaaaaaaaaaa")!).questions)).toHaveLength(10);
  });
  test("reset clears both copies", async () => {
    const { srv, local, store } = make();
    await store.completeLesson("l1");
    await store.reset();
    await store.flush();
    expect(srv.db.has("browser-aaaaaaaaaaaa")).toBe(false);
    expect(Object.keys((await local.load()).lessons)).toHaveLength(0);
  });
});

describe("chooseProgressStore", () => {
  test("uses the server when health says a store is on", async () => {
    const srv = fakeServer();
    expect(await chooseProgressStore(new FakeStorage(), srv.fetcher)).toBeInstanceOf(ApiProgressStore);
  });
  test("uses the browser when the store is off, the server is down, or the answer is odd", async () => {
    const off = async () => Response.json({ progress: { store: "off" } });
    const old = async () => Response.json({ status: "ok" }); // an API from before R15
    const bad = async () => new Response("no", { status: 500 });
    for (const f of [off, old, bad, fakeServer({ down: true }).fetcher]) {
      expect(await chooseProgressStore(new FakeStorage(), f)).toBeInstanceOf(LocalStorageProgressStore);
    }
  });
  test("browser storage keeps its old key so existing progress still loads", async () => {
    const s = new FakeStorage();
    s.setItem(STORAGE_KEY, JSON.stringify(withLessonDone(emptyProgress(), "l1")));
    const store = await chooseProgressStore(s, async () => Response.json({ progress: { store: "off" } }));
    expect(Object.keys((await store.load()).lessons)).toEqual(["l1"]);
  });
});
