// Picks where progress is kept, once, when the app starts.
//
// The server decides: /api/health says which progress store it runs
// (PROGRESS_STORE on the Go side). "off" (or an unreachable server) means the
// browser keeps it, exactly as before. So switching is one environment
// variable on the server, with no rebuild of the web app.
import { ApiProgressStore, getClientId } from "./apiProgressStore";
import { LocalStorageProgressStore, type KeyValueStorage, type ProgressStore } from "./progress";

export async function chooseProgressStore(
  storage: KeyValueStorage | null = safeStorage(),
  fetcher: (u: string, i?: RequestInit) => Promise<Response> = (u, i) => fetch(u, i),
): Promise<ProgressStore> {
  const local = new LocalStorageProgressStore(storage);
  try {
    const r = await fetcher("/api/health", { cache: "no-store" });
    if (r.ok) {
      const kind = ((await r.json()) as { progress?: { store?: string } }).progress?.store;
      if (kind && kind !== "off") return new ApiProgressStore(local, getClientId(storage), fetcher);
    }
  } catch { /* server unreachable: browser storage */ }
  return local;
}

function safeStorage(): KeyValueStorage | null {
  try { return typeof window === "undefined" ? null : window.localStorage; } catch { return null; }
}
