# Riichi Pro Trainer

Teaches riichi mahjong from zero and trains players to pass the WRC riichi pro exam.
Go backend, Next.js/TypeScript frontend, Docker. Progress in browser storage by default.

## Rules and exam reference (source of truth)
- docs/RULES.md: the exam's ruleset (WRC), with citations. Must cover: yaku list with han (closed/open), fu table, point and payment tables (dealer/non-dealer, ron/tsumo), limit hands, kiriage and other variants, riichi sticks, honba payments, renchan conditions, tie-breaks, seat selection procedure, game length, and the scoring system: starting points, return points, oka, and uma (fixed vs floating, with exact tables).
- docs/EXAM.md: what the pro exam covers, with citations.
- If a rule or exam detail can't be verified, say so explicitly. Do not invent. Engine behavior follows docs/RULES.md; ruleset options are configuration, not hard-coded.

## Track 1: Learn (beginner, interactive, visual, unlocking in order)
Lessons introduce terms with definitions and use interactive tile visuals plus a short check:
1. Tiles and suits; four copies of each tile.
2. Sequences vs triplets; four sets and a pair; chiitoitsu and kokushi as exceptions.
3. The dead wall; the discard pile and what it tells you.
4. Complete hand vs valid hand (yaku); why a yaku is required; what dora is and why it is not a yaku.
5. Riichi vs dama; chi, pon, kan; showing called tiles; declaring ron and tsumo.
6. Reading common waits; common yaku.
7. Match format: seat selection, dealer and rotation, honba, renchan, how a game ends.
8. Scoring a game: starting points, uma, and oka, why placement matters beyond raw points.

## Track 2: Train (advanced, pro exam)
- T1 Waits: complex waits, chinitsu (full flush) waits.
- T2 Hand scoring: randomized complete, valid hands (open or closed) showing seat wind, table wind, ron or tsumo, dora, riichi. User finds yaku, han, fu, and exact payments (dealer vs non-dealer; ron vs tsumo split).
- T3 Scoring table memorization.
- T4 Match rules: floating vs regular uma, seat selection methods, honba, renchan.
- T5 Game-state awareness: given scores, round (e.g. South 4), dealer, honba, riichi sticks, and uma/oka settings, find the minimum hand (han/fu, tsumo vs ron, direct hit on whom) to reach a target placement or to minimize uma loss. Answers depend on fu, honba, sticks, dealer status, and tie-breaks, so they are always computed by the solver, never hard-coded.
- T6 Exam-topic questions: offense, defense, push/fold, rules.
- Quiz questions use riichi terms WITHOUT inline definitions; the glossary page is reference only.

## Engine (Go, source of truth for answers)
- Tile model; hand parsing from compact strings like "123m456p789s1122z".
- Hand decomposition (including chiitoitsu, kokushi); wait detection; yaku detection; fu; han; payments.
- Game-state model and requirements solver (target placement -> minimum han/fu per win type; resulting uma/oka delta).
- Random hand generator and random game-state generator with verified answer keys (goroutines for batches, explained in a comment).
- Table-driven tests with known textbook hands (with sources) and invariant tests over thousands of generated cases.

## Learning features
Mark concepts for review; record progress; force a review pass after too many misses; track weak topics; glossary page (yaku, riichi, tanyao, ryanmen, sanmenchan, oya kaburi, pao, honba, renchan, kandora, uradora, uma, oka, and more).

## Tiles and visuals
Draw tiles as SVG components with original artwork (no copyrighted tile sets) and aria-labels like "3 of bamboo". Reusable Tile, Hand, DiscardPile, Meld components.

## Data layout
data/glossary.json, data/lessons/*.json, data/questions/*.json, data/scoring/, docs/RULES.md, docs/EXAM.md, docs/CURRICULUM.md