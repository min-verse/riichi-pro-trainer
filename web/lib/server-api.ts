// Calls the Go API from server components (inside Docker: http://api:8080).
export async function apiGet<T>(path: string): Promise<T | null> {
  const base = process.env.API_URL ?? "http://localhost:8080";
  try {
    const res = await fetch(`${base}${path}`, { cache: "no-store" });
    if (res.status === 404) return null;
    if (!res.ok) throw new Error(`${path}: ${res.status}`);
    return (await res.json()) as T;
  } catch (e) {
    if (e instanceof TypeError) throw new Error("The Go API is not reachable"); // network failure
    throw e;
  }
}
