# EXAM: WRC pro certification (WRPM)

Status: **draft for owner review (R1 part 2)**. Researched 2026-12-15.

"The WRC riichi pro exam" is the **World Riichi Professional Mahjong (WRPM) Professional Certification Exam**, run by the World Riichi Championship. Everything below is cited. Anything I could not verify is marked **unverified** and listed in [§8](#8-unverified--open-questions) and in PROGRESS.md.

## 0. Sources

None of the web pages show a publication or "last updated" date. All were accessed 2026-12-15.

| Key | Source | URL |
|---|---|---|
| **[A]** | "About WRPM" (same content is served at /wr-pro) | https://www.worldriichi.org/about-wrpm |
| **[B]** | "Become a Pro" (older-looking page that conflicts with [A] on some points) | https://www.worldriichi.org/become-a-pro |
| **[P]** | "Apply to be a Pro!" | https://www.worldriichi.org/apply-to-be-a-pro |
| **[X]** | **"WRPM 2025 Practice Exam A"**, the official sample test linked from [P] (Google Form). Structure read from the form's embedded data. Hand and tile pictures are images that I could not read. | https://docs.google.com/forms/d/e/1FAIpQLScggr--QcU-spwkOxaWGiGLu8qdq1Ej8oIOCivBy4tKk--CNg/viewform |
| [S] | WRC post on X announcing applications open, first testing window 4 Oct, deadline 21 Sep. The year is not in the snippet I saw (likely 2025). **unverified**: seen only as a search-result snippet. | https://x.com/WorldRiichi/status/1958286225141297592 |
| [R] | WRC Rules 2025 (see RULES.md) | https://worldriichi.org/s/WRC-Rules-2025-42fx.pdf |
| [PEN] | WRC Penalties 2025 (separate document; not yet summarized in RULES.md) | https://worldriichi.org/s/WRC-Penalties-2025.pdf |

---

## 1. Process overview

Per [A]: "The WRPM exam consists of multiple phases including a written exam, an interview, a skills exam, and an in person procedures exam." After the first three, a candidate is a **provisional pro**. Full status requires the in-person procedures and protocol exam "under the watch of a certified examiner" [A].

| Phase | What [A] says | Format details known |
|---|---|---|
| 1. Written exam | Tests "the WRC rules, scoring, chinitsu, and comeback conditions over the course of a 45 minute online exam". Run on "Quilgo, an online testing platform approved by JPML". | 45 minutes, online. Structure in §2, from the practice exam [X]. |
| 2. Interview | Used "to gauge your experience, what type of a player you are, and your motivations". | Length and format not stated. |
| 3. Skills exam | "playing several hanchan on RonRon" for examiners to review "your baseline playing skills". | Number of hanchan not stated. |
| 4. In-person procedures | "Your tile handling, gameplay procedures, and protocol will be tested." In-person testing "may be available at WRPM branches" in the future. | Not stated. |

- **Evaluation:** "You will be evaluated on mahjong knowledge, scoring capabilities, procedures and attitude" [A]. [B] says "etiquette and attitude".
- **Model:** "The World Riichi Pro Test will be set up in the same way as those of professional organizations in Japan" [A]. Partners: Japan Professional Mahjong League, Nihon Pro Mahjong, Mahjong Union [A][B].
- **Ruleset:** WRC rules [A]. The practice exam says "All rulings will be from the current 2025 WRC Rules" [X Part 1]. So **RULES.md (`wrc-2025`) is the right ruleset.**
- **Language:** no Japanese required; "the test will only be supported in English at least initially" [A][B].
- **Application:** online application including a personal statement and mahjong history [P]. "Application is not a guarantee of admittance" [P]. Response "up to 15 business days" [P].

---

## 2. Written exam structure (from the official practice exam)

From [X], "WRPM 2025 Practice Exam A": **45 minutes, 4 parts**. In the live exam you must submit before time runs out. The practice form is auto-scored, so answer **formatting matters**. In the live exam, graders review formatting "to catch any correct answers the form could not read properly".

| Part | Content | Questions | Points |
|---|---|---|---|
| 1. Rules and Procedures | Multiple choice, one correct answer, based on WRC 2025 rules | 10 | 1 each = 10 |
| 2. Scoring | 8 hands × 4 win cases | 32 | 1 each = 32 |
| 3. Chinitsu | List every wait of a pure-flush hand | 10 | 2 each = 20 |
| 4. Comeback Conditions | 4 all-last scenarios × 3 win cases | 12 | 2 each = 24 |
| **Total** | | **64** | **86** (computed from the per-part figures) |

**unverified:** these counts come from the *practice* exam. [A] doesn't confirm the live exam uses the same counts. No pass mark is published.

### Part 1: Rules and Procedures
Multiple choice (2–4 options), one correct answer [X]. The practice questions cover:
- Penalty amounts and dead-hand consequences ([PEN] material).
- How long you have to call a discard.
- Quads while in riichi.
- The standard uma.
- When a hand "ends" for timing purposes.
- Double-wind pair fu.
- Abortive draws.
- Robbing a concealed quad for thirteen orphans.
- Riichi quad conditions.

Several of these are answered directly in RULES.md (uma §14, double-wind pair §3, abortive draws §10, chankan §2, riichi quad §7, call timing [R §8.1], hand-end timing [R §10.1]). **Penalty questions need the separate Penalties document**, which RULES.md does not yet cover (see §8).

### Part 2: Scoring
Instructions [X]:
- Score each hand for **all 4 win cases**: Dealer Ron, Dealer Tsumo, Non-Dealer Ron, Non-Dealer Tsumo.
- Every hand is **East 1, 0 repeats (honba)**. The dealer is East and the non-dealer is South.
- **No riichi, no dora.** The winning tile is shown next to each win case. The hands are pictures (not readable by me).

Answer format:
- Ron: `xxxx`
- Dealer tsumo: `xxxx all`
- Non-dealer tsumo: `xxxx/xxxx`

Only the **payment** is graded, not yaku, han, or fu, which are worked out internally. Win type and seat wind both change yaku and fu: tsumo vs ron, menzen tsumo, a closed-ron +10 fu, and East-seat vs South-seat wind triplets and pairs.

### Part 3: Chinitsu
Instructions [X]:
- "Write all the waits for the following chinitsu hands."
- Waits are listed as **ascending digits**, e.g. `2345`.
- "**Do not include tiles that already have all 4 copies in the hand.**"

Hand images are not readable, so the hand sizes are unknown.

### Part 4: Comeback Conditions
Instructions [X]:
- "All scenarios occur in all last. Fill in the minimum hand score required to take 1st place."
- "**You must take 1st place, and ties do not count.**"
- "**All hands must be 60 fu or below** (no 70 fu+ hands)."
- Enter direct-hit scores as `xxxx` and tsumo scores as `xxxx/xxxx`.
- "**State the score before the honba or deposits are added.**"

Each scenario gives the round (South 4), the honba count, the riichi deposits on the table, all four scores (the dealer is East), and which seat you are. You are a non-dealer in every practice scenario. Three answers are asked per scenario:
- **Direct hit** on the leader. In the practice scenarios this is the dealer.
- **Direct hit on the others**, one shared answer for the players other than the leader.
- **Tsumo.**

The practice scenarios include 0–4 honba and 0–2 deposits [X]. I have not worked out the answers here. They must come from the solver (see §5).

---

## 3. Fees, schedule, retakes

| Item | Value | Source |
|---|---|---|
| Exam fee | $75 USD / €75 EUR (taxes may apply) | [P]; [A] "slated to cost 75 USD/Euros" |
| Retest | $25 / €25 if within 12 months | [P] |
| After passing | Sign an agreement, plus a $30 / €30 monthly subscription ([A]: or $300 / €300 a year) | [P][A] |
| Frequency | "offered biannually, although our first round of public exams may differ based on demand" | [A] |
| Applications | [A]: "Applications are currently closed." Exam periods are posted in advance. | [A] |
| Next window | **unverified** | — |

---

## 4. Conflicts between sources

- **Pro count:** [A] says "6 provisional pros". [B] says "As of 2026, we are approximately 40 professionals". [A] looks older.
- **Exam administration:** [B] says "We are reviewing how best to administer the test" and "There may also be a fee". [A] and [P] give concrete details. This doc treats [A] and [P] as current.
- **Wording:** [B] evaluates "etiquette and attitude", while [A] says "procedures and attitude".

---

## 5. What this means for the app

Mapped to the tracks in riichi-pro-trainer/CLAUDE.md.

| Exam part | App track | Requirements found |
|---|---|---|
| Part 1 Rules & Procedures | T4, T6 | Multiple choice in WRC 2025 rules, **including penalties**. |
| Part 2 Scoring | T2, T3 | Drill mode that matches the exam: E1, 0 honba, no riichi/dora, dealer = East, and non-dealer = South, and the user answers **4 payments per hand** in the exam's formats (`xxxx`, `xxxx all`, `xxxx/xxxx`). Keep the existing yaku/han/fu mode as a learning step. |
| Part 3 Chinitsu | T1 | Answer is ascending wait digits. **Exclude tiles of which the hand already holds all 4.** The engine needs this as an option of wait detection. |
| Part 4 Comeback | T5 | Solver mode: all-last, goal = **sole** 1st (a tie fails even though WRC splits uma), **fu ≤ 60**, minimum hand reported as the **base payment before honba/deposits**, three cases (direct hit on the leader / direct hit on others / tsumo), honba and deposits counted in the reachability check. |
| Timing | all | A 45-minute timer and a **timed mock-exam mode** (4 parts, 86 points, auto-checked formatting). |

Schema follow-ups for later steps (not done here):
- `game-state-drill.goal` needs a `ties_count` flag (the exam says ties don't count) and a `max_fu` limit.
- `scoring-drill.answer.payments` should be able to express all 4 win cases for one hand shape.

---

## 6. Not covered by the exam (from what I could find)

- **Floating uma:** no exam source mentions it. The practice question on uma asks for the standard WRC uma. Track T4 "floating vs regular uma" (CLAUDE.md) has no exam backing so far.
- **Push/fold, defense, efficiency (T6):** not in the written exam [A][X]. They may matter for the **skills exam** (hanchan on RonRon), which [A] describes only as evaluating "baseline playing skills".
- **Seat-selection procedure:** not in the practice exam. It may fall under procedures (phase 4). **unverified**.

---

## 7. What the app cannot help with

The interview, the RonRon skills hanchan and the in-person tile-handling exam are outside a web trainer's scope, except as checklists. [A] gives no rubric for them.

---

## 8. Unverified / open questions

1. **Pass mark:** not published anywhere I found.
2. **Live-exam question counts:** known only from the practice exam (64 questions / 86 points).
3. **Contents of the scoring and chinitsu hands:** images I couldn't read, so hand sizes and difficulty are unknown.
4. **Next testing window and dates:** [A] says applications closed. [S] (snippet only) mentions a 4 Oct window. I could not verify a 2026 or 2027 window.
5. **Skills exam:** number of hanchan and grading criteria are not stated.
6. **Interview and in-person exam:** formats and rubrics not stated. Whether seat selection or other procedures are tested is **unverified**.
7. **Penalties:** the exam tests them, but RULES.md does not summarize the WRC Penalties 2025 document. This needs a follow-up step (owner decision).
8. **Floating uma (T4):** no exam evidence. The owner should decide whether to keep it as an optional topic.
9. **Partnership claims** (JPML / Nihon Pro / Mahjong Union, Quilgo "approved by JPML"): these are WRC's own statements and were not independently checked.
10. **Page dates:** no WRPM page is dated, and [A] and [B] conflict. Recheck before release.
