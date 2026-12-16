# Review list (R17, 2026-12-15)

What a human must still check, decide, or build. Source of detail: `../PROGRESS.md` (open questions per step), `docs/RULES.md` §20-§23.

## A. Needs review: content (counted by script from `data/`)

| Content | needs_review / total | Which |
|---|---|---|
| Lessons | 8 / 33 | 3.3 (what discards hint at), 4.2 (aim for a yaku), 5.1 ("dama" is a community term), 6.1 and 6.2 (wait-shape names are community terms), 6.3 (the no-yaku wait; karaten treated as noten), 8.2 (oka definition comes from the engine; RULES.md gives only 0), 8.3 ("comeback", "direct hit") |
| Glossary | 19 / 120 | dama, wait, ryanmen, kanchan, penchan, shanpon, tanki, sanmenchan, multi-sided-wait, **oya-kaburi**, chonbo, oka, floating-uma, comeback, direct-hit, all-last, safe-tile, push-fold, karaten |
| Questions | 24 / 271 | defense-push-fold: 6 judgment questions (source kind `original`; need a strong player); learn-6: 6; learn-8: 2; placement: 5 (floating uma table); rules-match: 5 (4 floating uma, 1 three-way tie) |

## B. Needs review: rules (`docs/RULES.md`)

1. License: ShareAlike/NonCommercial implications of reusing WRC text (§0).
2. No-kiriage values are computed, not quoted (§4).
3. 20 fu ron cells in the table look unreachable under WRC (§5).
4. Karaten (a hand waiting only on tiles it holds all four of): not settled by WRC (§10).
5. Three- and four-way tie averaging is inferred (§15).
6. Seat-order tie-breaks in other rulesets: no source (§15).
7. Floating uma: informal source only (§17).
8. Which ruleset the real pro exam uses (WRC vs a Japanese league): not settled in `docs/EXAM.md`.
9. WRC rulebook revision: re-check the link before shipping (§20.9).
10. Engine interpretations: §21 (R3a), §22 (R3b), §23 (R3c, 19 items, including: game ends after this hand; floating uma at exactly return points; "minimum hand" = smallest payment, then fewest han, then fewest fu; generator weights are my own design).

## C. Decisions waiting on you

1. **oya kaburi** is not confirmed: not in WRC Rules or RULES.md. The glossary entry ("the dealer pays the double share of a non-dealer's tsumo") came from informal Japanese sites. Give a source you trust.
2. **Penalties** (chonbo, dead hands, call time limit): the exam tests them, but no RULES.md section exists. Needs the WRC Penalties document (blocked T6 subtopic, no lessons, no questions).
3. **Karaten** at exhaustive draw: how should the exam treat it?
4. **Deployment shape**: two services (default) or one (`docs/SINGLE-SERVICE.md`); see `docs/DECISIONS.md`.
5. **Re-seeding after a server wipe** (browser copy refills the server): keep, or make the server win?
6. **Completion rule** for lessons (all checks right, unlimited tries): add a pass mark?
7. **Thresholds**: review after 3 wrong answers; weak topic = under 70% over at least 3 answers.
8. Scoring drill asks payment **before honba and sticks**; game-state drill asks han/fu, not payment format. Change either?
9. Generated hands: about 2.4% yakuman and 14% with a quad; filter or reweight?
10. Answer positions skew (placement: a/d 15 each, b/c 10 each); reshuffle?
11. Wait-drill "exam" difficulty for chinitsu is my estimate (EXAM.md part 3 not readable).
12. Judgment questions and the palette (colors are my own) need a human eye.
13. Floating-uma table is informal; keep it optional or drop it.

## D. Remaining TODO (not built)

- **Logo:** `web/components/Logo.tsx` and `web/app/icon.svg` are placeholders until your SVG is drawn (`docs/BRANDING.md`).
- **Palettes** (peach, dark pink, purple, blue) are my picks, checked for AA contrast but not designed with you. Retune in `globals.css`.
- **Cheat sheets vs WRC:** the four sheets follow EMA 2025 rules. Only the kiriage cell was compared with `RULES.md`; compare the rest of the table and the yaku details with the engine before relying on them (`docs/ASSETS.md`).
- **Longhorn Riichi sheet** (CC BY-NC 4.0) is not bundled; ask the author if you want it.
- **Repo license** is undecided. The WRC text is CC BY-NC-SA, the sheets are CC BY-SA: choose a license with that in mind.
- **Standalone repo:** `scripts/export-standalone.sh <folder>` builds the new repo layout; nothing pushed.
- `/demo` is still reachable by URL (hidden from search, not linked); delete it or keep it as a developer gallery.

- **Penalties** section, lessons, and questions (see C2).
- Glossary links inside lessons and questions (glossary page exists, links do not).
- Terms cut from the 120-term glossary: chanta, junchan, honroutou, sanshoku doukou, tenhou, chihou, and other rare yaku/yakuman (T2 may need them).
- Tenpai-payment (3,000 noten) is a constant in a test, not an engine function.
- The engine does not record which player a meld was called from (melds draw "left").
- Drill responses include the answer key (fine for self-study, not a graded exam).
- Game-state drill: no payment-entry mode; no "next smaller hand fails" step; wait drill shows no groupings.
- Progress records have no dates, so no streaks or over-time view (needs progress version 3).
- Not modeled in the solver: draws, wins by other players, hero riichi, multiple yakuman.
- Postgres and hosted stores, login, per-user home page: stubs and designs only (`docs/PERSISTENCE.md`).
- No rate limiting on `/api/progress`; anonymous id is not authentication.
- Lesson schema has no wall diagram or multi-tile tap.
- Questions are a starter set (50 per bank); you said you may add more.
- Browser/e2e/axe scripts live in the scratchpad, not the repo (can become npm scripts).
- `scripts/validate-schemas.mjs` needs `npm i ajv ajv-formats` first.

## E. Not tested

- Real screen reader (VoiceOver), Safari, Firefox, Windows high contrast.
- Any deploy to Vercel or Render; any real database or hosted store; any sign-in provider.
- The single-container image on Render's 512 MB limit.
- Free-tier terms change: re-read the pages in docs/RUN-AND-DEPLOY.md section 4 before relying on them.
