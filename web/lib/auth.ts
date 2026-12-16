// Who is using the app. Today: nobody in particular (an anonymous browser).
//
// AuthProvider is the seam for user login. The rest of the app asks it two
// things: "who is this?" and "how do I prove it to the server?". Today's
// implementation answers "an anonymous browser" and proves it with the id from
// apiProgressStore.ts. A real login would be another class (see the commented
// one below) and ProgressProvider/ApiProgressStore would call authHeaders()
// instead of building the X-Client-Id header themselves.
//
// STATUS: the interface and AnonymousAuth are live but not yet called by
// ApiProgressStore (it still builds its own header). Wiring it in is part of
// switching login on; docs/STORAGE.md lists the steps.

export interface Account {
  id: string;
  /** What the header shows, e.g. an email address. Absent for anonymous users. */
  label?: string;
}

export interface AuthProvider {
  /** The signed-in account, or null when anonymous. */
  current(): Promise<Account | null>;
  /** Headers to send with requests to /api/progress. */
  headers(): Record<string, string>;
  signIn?(): Promise<void>;
  signOut?(): Promise<void>;
}

/** No login: progress belongs to this browser. */
export class AnonymousAuth implements AuthProvider {
  constructor(private readonly clientId: string) {}
  async current() { return null; }
  headers() { return { "X-Client-Id": this.clientId }; }
}

// ---- STUB (commented out): a cookie-session login against the Go API -------
// Matches auth/login_stub.go. The browser sends the session cookie by itself
// (credentials: "include"), so headers() is empty. Sign-in is a redirect to the
// provider or an emailed link; there is no password form in this app.
//
// export class SessionAuth implements AuthProvider {
//   async current(): Promise<Account | null> {
//     const r = await fetch("/api/me", { credentials: "include" });
//     return r.ok ? ((await r.json()) as Account) : null; // 401 means signed out
//   }
//   headers() { return {}; }
//   async signIn() { window.location.href = "/api/auth/start"; }
//   async signOut() { await fetch("/api/auth/logout", { method: "POST", credentials: "include" }); }
// }
//
// The header would show: current()?.label ?? "Sign in" (a link to /sign-in).
