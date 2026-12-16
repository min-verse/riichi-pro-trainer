// MOCK (all commented out): the per-user home page, /me.
//
// What it is: the page a signed-in learner lands on. It reuses the pieces that
// already exist, so the real version is mostly layout:
//   - ProgressOverview  (components/ProgressOverview.tsx) for the numbers
//   - nextLesson()      (lib/unlock.ts) for the "Continue" button
//   - weakTopics()      (lib/stats.ts) for "Practice this next"
// The only new data is the account (lib/auth.ts) and, optionally, a streak,
// which needs a date on each answer (progress has none yet; see docs/STORAGE.md).
//
// To switch it on: move this file to app/me/page.tsx, uncomment, add the
// "My page" link to MainNav for signed-in users, and redirect to /sign-in when
// current() returns null.
//
//   +---------------------------------------------------------------+
//   | Riichi Pro Trainer   Learn Train Quiz Glossary Progress  [kt] |  <- header shows the account
//   +---------------------------------------------------------------+
//   |  Welcome back, <label>                                        |
//   |                                                               |
//   |  +-----------------------------+  +-------------------------+ |
//   |  | Continue                    |  | Practice next           | |
//   |  | 6.2 Complex waits           |  | * Match rules: honba 46%| |
//   |  | [ Continue lesson ]         |  | * Waits: chinitsu   58% | |
//   |  | Lessons 21 of 33  [=====-- ]|  | [ Quiz my weak topics ] | |
//   |  +-----------------------------+  +-------------------------+ |
//   |                                                               |
//   |  Exam question bank   tried 120 of 200   [========--------]   |
//   |    Waits 80%   Rules 74%   Placement 61%   Exam topics 70%    |
//   |                                                               |
//   |  Marked for review (3)                          [ Quiz them ] |
//   |  Recent activity (needs dates)   Mon Tue Wed Thu Fri Sat Sun  |
//   |                                   ##  .   ##  ##  .   .   ##  |
//   |                                                               |
//   |  [ Download my data ]   [ Delete my account and data ]       |
//   +---------------------------------------------------------------+
//   Phone: the two cards stack; the activity strip scrolls inside a labeled region.
//   Accessibility: one h1, each card an <section aria-labelledby>, the activity
//   strip needs a text equivalent ("Active on 4 of the last 7 days").
//
// import Link from "next/link";
// import { ProgressOverview } from "@/components/ProgressOverview";
// import type { Account } from "@/lib/auth";
//
// export default function UserHome({ account }: { account: Account }) {
//   return (
//     <>
//       <h1>Welcome back{account.label ? `, ${account.label}` : ""}</h1>
//       <ProgressOverview />  {/* the same numbers as /progress, laid out as cards */}
//       <p><Link className="btn secondary" href="/api/me/export">Download my data</Link></p>
//     </>
//   );
// }
//
// MOCK DATA for design reviews and screenshots (shape = lib/progress.ts Progress):
//
// export const MOCK_PROGRESS: Progress = {
//   version: 2,
//   lessons: { "learn-1-1-suits-and-honors": { completedAt: "2026-03-02T18:00:00.000Z" } },
//   questions: { "q-waits-001": { attempts: 3, right: 2, correct: true, firstTry: false, lastCorrect: true, lastChoice: "b", topic: "train.t1.simple" } },
//   marked: { "q-waits-014": true },
//   drills: { "waits:simple": { attempts: 12, right: 9 }, scoring: { attempts: 20, right: 11 } },
// };

export {}; // keeps this file a module while everything above is commented out
