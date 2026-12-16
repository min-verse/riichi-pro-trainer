# CURRICULUM: Learn modules 1–8 and Train modules T1–T6

The ordered plan for all teaching content. It is a plan only: **no content files exist yet**. Lessons are written in R6–R7, glossary in R8, quiz questions in R9a–d, and the Train UI is R12.

Every rule or number used in a lesson comes from `docs/RULES.md` (WRC Rules 2025, ruleset `wrc-2025`); the section is named per lesson. Exam coverage comes from `docs/EXAM.md`. Where RULES.md has no section yet, the lesson says so and the content step must add the source before writing, otherwise the item is `needs_review: true` ([riichi-pro-trainer/CLAUDE.md]: never invent rules).

---

## 1. Conventions

**Ids and topics.** Lessons are `learn-<module>-<n>-<slug>` (e.g. `learn-2-3-chiitoitsu-kokushi`) with topic `learn.<module>` (shared/schemas/common.schema.json). Train modules use topic `train.t<n>` with a subtopic, e.g. `train.t1.chinitsu`.

**One chain.** `lesson.schema.json` allows one `unlocks_after` id, so Learn is a single linear chain in the order of §2. "Depends on" in each lesson names the *concepts* it uses. Every one of them is introduced in an earlier lesson, and every term a lesson uses is either introduced in it or in an earlier lesson. §4 checks this.

**Lesson shape** (matches the lesson schema, which allows `text`, `tiles`, and `check` steps):
1. `text`: the goal in plain words, one new idea at a time.
2. `tiles`: the interactive visual (compact tile strings, `interactive: true` where the learner taps).
3. `check`: one `question_id` pointing at a quiz question. Lesson checks are multiple choice or tap-the-tiles; they are marked **tap** below when the answer is tiles tapped on the visual. Learn checks use only terms already introduced (the quiz-without-definitions rule applies from R9, and the glossary is reference only).

**Visual vocabulary.** The four reusable components from CLAUDE.md: `Tile` (one tile), `Hand` (a row of tiles with optional gap for the drawn tile), `Meld` (a called group with the called tile sideways), `DiscardPile` (the river, tiles in order, riichi tile sideways). Visuals say which of these they use. All tile art is original SVG; each tile has an aria-label such as "3 of bamboo".

**Answers are computed.** Where an answer depends on tiles, it must come from the engine at content-build time (working rule 6): waits from `Waits`, completeness from `Decompose`/`IsComplete`, scoring from `Score`, payments from `Pay`, placements from `Solve`/`Standings`. The check below says which function. Hands in this document are *candidates*; each was checked against the engine here unless marked "(verify)".

**Red fives.** None in WRC (RULES.md §1), so no lesson shows red fives (the `0` notation is never used).

---

## 2. Learn track (beginner, unlocking in order)

Eight modules, 33 lessons. Order is the unlock order.

| # | Module | Lessons |
|---|---|---|
| 1 | Tiles and suits | 1.1–1.3 |
| 2 | Sets and hands | 2.1–2.4 |
| 3 | The wall and the discards | 3.1–3.3 |
| 4 | Winning and yaku | 4.1–4.4 |
| 5 | Playing a hand | 5.1–5.5 |
| 6 | Waits, yaku and points | 6.1–6.7 |
| 7 | The match | 7.1–7.4 |
| 8 | Scoring a game | 8.1–8.3 |

### Module 1: Tiles and suits

**1.1 `learn-1-1-suits-and-honors`**
- *Goal:* name the three number suits (man/characters, pin/circles, sou/bamboo) and the seven honors (four winds, three dragons); read a tile string like `123m`.
- *Introduces:* tile, suit, honor, wind, dragon.
- *Depends on:* nothing.
- *Visual:* `Tile` gallery of all 34 kinds in a grid, tap one to hear/see its name and aria-label; the compact notation shown beside each (1m… 7z).
- *Check:* which of these is an honor tile? (tap one of six tiles shown). Answer: fixed fact.

**1.2 `learn-1-2-four-copies`**
- *Goal:* a set has 136 tiles: 34 kinds × 4 copies; you can never hold or see more than four of a kind.
- *Introduces:* copies, kind.
- *Depends on:* 1.1.
- *Visual:* `Hand` of `1111m` with a fifth `1m` grayed out and "already 4" shown; a counter showing how many copies of the tapped kind are visible.
- *Check:* how many 5-pin tiles are in the whole set? Answer 4 (34×4=136 computed from `NumKinds`, `CopiesPerKind`).
- *Rules:* RULES.md §18 ("A player may hold four identical tiles without declaring a quad").

**1.3 `learn-1-3-terminals-and-simples`**
- *Goal:* terminals (1 and 9 of a suit), simples (2–8), and why the tile kinds are grouped this way (they come up again in yaku).
- *Introduces:* terminal, simple.
- *Depends on:* 1.1.
- *Visual:* `Hand` of `19m19p19s1234567z` with a toggle that colors terminals, honors, and simples differently.
- *Check (tap):* tap every terminal in a 13-tile hand (candidate `129m459p6788s123z`: answer 1m, 9m, 9p; computed from `IsTerminal`).

### Module 2: Sets and hands

**2.1 `learn-2-1-sequences-and-triplets`**
- *Goal:* a sequence is three consecutive tiles of one suit; a triplet is three of one kind; honors can form triplets but never sequences; sequences never wrap (8-9-1 is not one).
- *Introduces:* sequence, triplet, set (group), pair.
- *Depends on:* 1.1, 1.2.
- *Visual:* `Hand` of 3 tiles the learner rearranges; the app shows "sequence", "triplet" or "neither" live (computed from the tile model).
- *Check (tap):* from `123m555p789s77z` tap the groups that are triplets.

**2.2 `learn-2-2-complete-hand`**
- *Goal:* a complete hand is 14 tiles: four sets and a pair.
- *Introduces:* complete hand, standard hand (the "four sets and a pair" shape).
- *Depends on:* 2.1.
- *Visual:* `Hand` of `123m456p789s11122z` (14 tiles) with the four sets and the pair brackets drawn in from `Decompose`; a "break it" mode where the learner swaps a tile and the brackets disappear.
- *Check:* is `123m456p789s11122z` a complete hand? Computed by `IsComplete`. A second item with a near miss (`123m456p789s11123z`) for "no".

**2.3 `learn-2-3-chiitoitsu-kokushi`**
- *Goal:* the two exceptions to four sets and a pair: seven *different* pairs (chiitoitsu), and one of each terminal and honor plus a duplicate (kokushi, thirteen orphans).
- *Introduces:* chiitoitsu (seven pairs), kokushi (thirteen orphans).
- *Depends on:* 2.2.
- *Visual:* `Hand` of `1133m5599p1122s44z` (seven pairs) and `119m19p19s1234567z` (thirteen orphans), each shown with its "shape" overlay; four of a kind is *not* two pairs for chiitoitsu (RULES.md §2, "seven different pairs"). Toggle to try making `1111m…` and see it rejected.
- *Check:* which hand is complete? Three hands shown, computed from `Decompose`.
- *Rules:* RULES.md §2 (Seven Pairs, Thirteen Orphans).

**2.4 `learn-2-4-melds-and-quads`**
- *Goal:* a set can be made by drawing (concealed) or by calling a discard (open, "meld"); a quad is four of a kind and counts as one set plus an extra tile drawn from the wall; an open hand is one with called sets.
- *Introduces:* meld, open hand, closed hand, quad.
- *Depends on:* 2.1, 2.2.
- *Visual:* `Meld` and `Hand` combined: the same hand shown closed (`123m456p789s11122z`) and open (one chi `123m` shown as a `Meld` with the called tile sideways); drag a called tile to see the hand become open.
- *Check:* which hands are open? (three hands, one with a concealed quad). Per RULES.md §2 ("closed"), a concealed quad keeps the hand closed (verify the exact WRC wording when writing).

### Module 3: The wall and the discards

RULES.md has no section describing the wall, the dead wall or the discard-pile conventions (it covers rules the exam and engine need). **Before writing R6 lessons 3.1–3.3 the content step must cite WRC Rules 2025's own text; until then those lessons are `needs_review: true`.**

**3.1 `learn-3-1-the-wall-and-draws`**
- *Goal:* how play proceeds: each player draws one tile from the live wall and discards one; the live wall runs out in an exhaustive draw.
- *Introduces:* live wall, draw, discard, exhaustive draw.
- *Depends on:* 2.2.
- *Visual:* an animated wall diagram: draw, discard, repeat, counter of tiles left (no tile art beyond `Tile`).
- *Check:* after you draw, how many tiles are in your hand? (14, then you discard to 13). Fixed fact.

**3.2 `learn-3-2-dead-wall-and-dora-indicators`**
- *Goal:* a part of the wall is never drawn (the dead wall); its top tile shows the dora indicator.
- *Introduces:* dead wall, dora indicator (not yet dora).
- *Depends on:* 3.1.
- *Visual:* wall diagram with the dead wall highlighted and the indicator flipped face up.
- *Check:* can the dead wall be drawn from during normal play? Fixed fact from the cited rule.
- *Rules:* none in RULES.md (see the note at the top of module 3).

**3.3 `learn-3-3-reading-the-discards`**
- *Goal:* the discard pile (river) is public: tiles a player discarded show what they do not need and, with other clues, what they may be waiting for; tiles in the river are also tiles you can no longer draw.
- *Introduces:* discard pile (river), safe tile (basic meaning only: a tile an opponent cannot win on).
- *Depends on:* 3.1, 1.2.
- *Visual:* `DiscardPile` for one opponent (e.g. `9s 1m 2p 3z 7s …`) plus your own `Hand`; tap a tile in your hand to see how many copies are already visible in rivers.
- *Check:* how many copies of the tapped tile can still be drawn? Computed from the visible tiles (counts, not a rule).

### Module 4: Winning and yaku

**4.1 `learn-4-1-complete-vs-winning`**
- *Goal:* a complete hand is not enough: a winning hand also needs at least one yaku. A hand that is complete but has no yaku cannot win.
- *Introduces:* yaku, valid hand (complete + yaku), ron/tsumo are **not** yet used.
- *Depends on:* 2.2, 2.3.
- *Visual:* two `Hand`s: an open complete hand with no yaku (candidate: `234567p345s55s` + pon of `9m`, ron on `4p`; this exact hand is the `ErrNoYaku` case in the engine tests) vs one with a Green dragon triplet; a red "no yaku" banner vs a green "yaku found" with the engine's yaku list (`Score`, `ErrNoYaku`).
- *Check:* does this complete hand have a yaku? (3 hands, computed from `Score`/`ErrNoYaku`). The open no-yaku hand teaches that open hands need one too.
- *Rules:* RULES.md §2, `ErrNoYaku` (dora are not yaku, WRC s3.5).

**4.2 `learn-4-2-why-a-yaku-is-required`**
- *Goal:* why the rule exists (it keeps hands purposeful and limits trivial wins); the easiest yaku to meet (tanyao, yakuhai, riichi) named, not detailed.
- *Introduces:* nothing new (consolidation).
- *Depends on:* 4.1.
- *Visual:* three `Hand`s each with one yaku highlighted by tile group.
- *Check:* tap the tiles that give this hand its yaku (candidate: a hand with a Green dragon triplet; computed from `Score`).
- *Note:* "why" is explanatory text, not a rule; no citation needed beyond RULES.md §2.

**4.3 `learn-4-3-dora-is-not-a-yaku`**
- *Goal:* dora tiles add han (value) to a hand that already has a yaku; they never make a hand valid on their own.
- *Introduces:* dora, han (as "hand value"; precise scoring comes in 6.5).
- *Depends on:* 4.1, 3.2.
- *Visual:* `Hand` with dora tiles marked; a switch that removes the only yaku and shows the hand becoming unwinnable even with three dora.
- *Check:* can a hand with no yaku and three dora win? No. Computed from `Score` (`ErrNoYaku`).
- *Rules:* RULES.md §8, §2.

**4.4 `learn-4-4-finding-the-dora`**
- *Goal:* the dora is the *next* tile after the indicator: 1→2…→9→1, East→South→West→North→East, Green→Red→White→Green (RULES.md §8); one indicator = one dora kind; several copies of the dora count several times.
- *Introduces:* indicator wraparound, kan dora, ura dora (names only; counted in 5.1 and 6.5).
- *Depends on:* 4.3, 3.2.
- *Visual:* `Tile` indicator beside an arrow to the dora; tap any indicator in the 34-tile grid to see the dora (`DoraFromIndicator`).
- *Check (tap):* indicator `9p`: tap the dora (`1p`). Indicator `4z`: tap the dora (`1z`). Computed from `DoraFromIndicator`.

### Module 5: Playing a hand

**5.1 `learn-5-1-riichi-and-dama`**
- *Goal:* a closed tenpai hand may declare riichi (say "riichi", discard sideways, pay a 1,000-point deposit) and then can't change the hand; staying silent is "dama". Riichi gives a yaku; dama needs another yaku.
- *Introduces:* tenpai, riichi, dama, riichi deposit (stick).
- *Depends on:* 4.1, 2.4.
- *Visual:* `Hand` of 13 tiles + `DiscardPile` showing the sideways riichi tile; a toggle "declare riichi" that locks the hand tiles and drops a stick.
- *Check:* can an open hand declare riichi? No (RULES.md §7: closed tenpai). Fixed fact; the lesson also checks that after riichi you must discard the drawn tile unless winning (verify the wording).
- *Rules:* RULES.md §7.

**5.2 `learn-5-2-calling-tiles`**
- *Goal:* chi (sequence from the player on your left), pon (triplet from anyone), kan (quad); the called tile goes sideways in the meld to show who it came from; swap-calling is forbidden: after a call you may not discard the called tile or the tile at the other end of a called sequence (RULES.md §18); the call must be made on time (see 5.5).
- *Introduces:* chi, pon, kan (daiminkan, ankan, shouminkan), call, swap-calling (kuikae).
- *Depends on:* 2.4, 3.3.
- *Visual:* `DiscardPile` of an opponent with the latest discard highlighted and three action buttons (chi/pon/ron); tapping chi shows the legal chi options from the hand and renders the `Meld`. An illegal swap-call discard is shown rejected, with the rule's reason.
- *Check (tap):* from `3456m11p` and a discard `5m` from your left, tap the legal chi (`345m`/`456m` choices). Computed from the call rules (verify the exact legal-call function, none exists yet; write it in R11 or compute with the tile model).

**5.3 `learn-5-3-ron-and-tsumo`**
- *Goal:* ron = win on another player's discard; tsumo = win on your own draw; the winning tile completes the hand (14 tiles).
- *Introduces:* ron, tsumo, winning tile.
- *Depends on:* 5.1, 4.1, 5.2.
- *Visual:* the same winning hand shown twice: once with a discard from an opponent (`DiscardPile` highlight) and once with the tile coming from the wall; a "declare" button that is disabled (grayed) for hands with no yaku.
- *Check (tap):* you hold `123m456p789s1122z` and declared riichi; of three discards (e.g. `1z`, `3z`, `2z`) tap the ones you can ron. Answer `1z`, `2z`; computed from `Waits` + `Score`.
- *Rules:* RULES.md §9, call precedence in §1.

**5.4 `learn-5-4-furiten-and-the-last-tile`**
- *Goal:* furiten: if a tile you wait on is in your own discards you may not win on any discard (ron), although you can still tsumo. Temporary and riichi furiten exist (names only).
- *Introduces:* furiten (permanent, temporary, riichi).
- *Depends on:* 5.3, 3.3.
- *Visual:* `Hand` of `123m456p789s1122z`-style tenpai with `DiscardPile` containing one of the waits; a "furiten" badge appears and the ron button disables, the tsumo button stays.
- *Check:* given hand + discard pile, can you ron `1z`? Computed from `Waits` against the pile.
- *Rules:* RULES.md §9 states only the consequence ("Furiten blocks every ron, including robbing a quad; tsumo is allowed"). The definitions of the three kinds must be cited from WRC Rules 2025 §8.11 before writing (verify).

**5.5 `learn-5-5-turn-order-and-timing`**
- *Goal:* priority when several players want the same discard (tsumo > ron by turn order > pon/kan > chi), and that only one player wins a discard (head bump) in WRC; calls have a time limit.
- *Introduces:* head bump, call priority.
- *Depends on:* 5.2, 5.3.
- *Visual:* four seats around a table, one discard, three players "reaching" for it; the app resolves who gets it step by step.
- *Check:* two players call ron on the same discard; who wins? The one closest after the discarder (RULES.md §9, §1).
- *Rules:* RULES.md §1, §9. The call time limit is not in RULES.md (verify before use).

### Module 6: Waits, yaku and points

**6.1 `learn-6-1-basic-waits`**
- *Goal:* the five wait shapes: ryanmen (two-sided), kanchan (closed), penchan (edge), shanpon (two pairs), tanki (single).
- *Introduces:* wait, ryanmen, kanchan, penchan, shanpon, tanki.
- *Depends on:* 5.1 (tenpai), 2.1.
- *Visual:* `Hand` of 13 tiles with the waiting shape highlighted and the winning tiles shown as ghosts: `23m` (1m, 4m), `24m` (3m), `12m` (3m), `89m` (7m), `11m22m` (1m, 2m), `5m` single (5m). The shapes are embedded in full 13-tile hands generated around each shape (computed with `Waits`).
- *Check (tap):* from a 13-tile hand, tap all winning tiles (`Waits`). One hand with several shapes.

**6.2 `learn-6-2-multi-sided-waits`**
- *Goal:* a shape can be waiting on more than the obvious tile. Count carefully: `3456m` waits on 3m and 6m; `2345678m` waits on 2, 5, and 8m (three-sided, "sanmenchan"); `4445m` waits on 3, 5, and 6m.
- *Introduces:* sanmenchan, multi-sided wait.
- *Depends on:* 6.1.
- *Visual:* one suit's tiles (7–10 tiles in `Hand`) where the learner taps every winning tile; correct tiles flip up with the sets shown (from `Decompose`).
- *Check (tap):* `3334m` → waits `2m 4m 5m`; `2223456m` → `1m 3m 4m 6m 7m` (all computed from `Waits`; both verified here).
- *Rules:* waits are a matter of tile structure only; the engine's `Waits` is the source for every answer.

**6.3 `learn-6-3-the-no-yaku-wait`**
- *Goal:* a wait does not help if the win would have no yaku; tenpai is about shape, a valid hand needs a yaku (links back to 4.1). A wait on only tiles you hold all four of (karaten) is treated as noten by this app for now (RULES.md §10, needs_review).
- *Introduces:* keishiki tenpai (yakuless tenpai: counts at an exhaustive draw, RULES.md §1/§10).
- *Depends on:* 6.1, 4.1.
- *Visual:* `Hand` waiting on a tile with no yaku in an open hand; the engine's `ErrNoYaku` shown for ron, tenpai still counted at draw.
- *Check:* "Is this hand tenpai?" yes/no, computed from `IsTenpai`; plus "can it win by ron?" computed from `Score`.
- *Open point:* karaten wording is an owner decision (RULES.md §20); keep this item behind a `needs_review` badge.

**6.4 `learn-6-4-the-common-yaku`**
- *Goal:* the yaku met in most games, with closed/open han: riichi, menzen tsumo, tanyao, yakuhai, pinfu, iipeikou, ittsu, sanshoku doujun, toitoi, chiitoitsu, honitsu, chinitsu (RULES.md §2 has the full table; the remaining yaku are drilled in T2).
- *Introduces:* every yaku name taught here (glossary ids in R8).
- *Depends on:* 4.1, 5.1, 6.1 (pinfu needs ryanmen), 2.3.
- *Visual:* one `Hand` per yaku with the yaku's tile groups highlighted (from `Score`'s reading); a "closed / open" toggle that changes the han (e.g. ittsu 2→1, chinitsu 6→5) from the engine, **not hard-coded**.
- *Check:* "Which yaku is this hand?" (tap the answer from six) for 6 hands generated by `GenerateHand` filtered to a single clear yaku (R4a).
- *Rules:* RULES.md §2.

**6.5 `learn-6-5-han-and-fu`**
- *Goal:* a hand's value is han (from yaku, dora, riichi) and fu (minipoints from the shape): fu from the 20 base, closed ron +10, tsumo +2, waits, triplets, quads, pairs; round up to 10. Seven pairs is 25 fu. Pinfu tsumo is 20 fu.
- *Introduces:* han, fu, base points, rounding.
- *Depends on:* 6.4, 6.1.
- *Visual:* a "fu receipt": a `Hand` on the left, line items on the right (20 base, +2 tsumo, +4 concealed simple triplet...) that tick as the learner taps groups; the total rounds up.
- *Check:* "How many fu is this hand?" for three hands, computed from `Score` (`Result.Fu`). Include one open pinfu-shape (20→30, RULES.md §3).
- *Rules:* RULES.md §3.

**6.6 `learn-6-6-from-han-fu-to-payments`**
- *Goal:* base points = fu × 2^(han+2), capped by limits (mangan 2,000 base at 5 han, 4 han 40 fu, and 3 han 70 fu; WRC also rounds 4 han 30 fu and 3 han 60 fu up to mangan, "kiriage"; haneman 6–7; baiman 8–10; sanbaiman 11–12; yonbaiman 13+; yakuman). Payments: ron — the discarder pays (dealer 6× base, non-dealer 4× base); tsumo — dealer pays double, shown as `xxxx all` (dealer wins) or `xxxx/xxxx` (non-dealer wins); round each payment up to 100. The glossary term "oya kaburi" (named in CLAUDE.md) belongs near here; its exact meaning must be verified from a source in R8 before it is defined (see §6).
- *Introduces:* base points, mangan and higher limits, kiriage, payment formats, dealer vs non-dealer.
- *Depends on:* 6.5, 4.3.
- *Visual:* the WRC scoring table (`docs/RULES.md` §4–5) as a scrollable grid with the learner's han/fu highlighted; a live four-payment panel (dealer ron, dealer tsumo, non-dealer ron, non-dealer tsumo).
- *Check:* "What does a non-dealer collect for 3 han 40 fu by ron?" and "by tsumo?" (5,200 and 1,300/2,600). Computed from `BaseValue` + `Pay`; include the 4 han 30 fu kiriage case.
- *Rules:* RULES.md §4, §5.

**6.7 `learn-6-7-yakuman-and-liability`**
- *Goal:* yakuman are worth a fixed 8,000 base (32,000 non-dealer ron, 48,000 dealer); different yakuman stack, but 13+ han is only yonbaiman. Liability (pao): the player who feeds the last set of Big Dragons, Big Winds, or Four Quads pays the winner's yakuman. There are no double yakuman for special waits in WRC.
- *Introduces:* yakuman, yonbaiman, liability (pao).
- *Depends on:* 6.6.
- *Visual:* `Hand` of a Big Dragons hand with `Meld`s; a seat diagram showing who feeds the last dragon and the payment split (computed from `Score` with `Liability`, R3b).
- *Check:* in the RULES.md §5/WRC §11.2.2 example (dealer, 1 honba, tsumo), how much does the feeder pay? 48,300 (engine: `Score` + `Liability`).
- *Rules:* RULES.md §2 (yakuman), §5 (liability), WRC Rules 2025 §11.2.1–11.2.2.

### Module 7: The match

**7.1 `learn-7-1-seats-dealer-and-rounds`**
- *Goal:* the four seats (East/South/West/North), the dealer is East; a hanchan has an East round then a South round (eight hands), no West round; the dealer role rotates when the dealer does not win or is not tenpai at a draw.
- *Introduces:* seat wind, round wind, dealer, hanchan, round, "South 4".
- *Depends on:* 5.3, 6.6 (dealer pays/receives more).
- *Visual:* a table diagram with the seat winds and a round marker "East 1 → South 4"; a "next hand" button advances and rotates seats (computed from `GameState`).
- *Check:* "Who is dealer in South 3 if p1 started as East?" p3. Computed from `GameState.Dealer` (`HandNumber-1`).
- *Rules:* RULES.md §11, §13.

**7.2 `learn-7-2-renchan-and-honba`**
- *Goal:* renchan: the dealer stays if they win or are tenpai at an exhaustive draw. Honba (counters) are added after a dealer win or any exhaustive draw, and all removed when a non-dealer wins; each adds 300 to a ron (100 from each payer to a tsumo). The riichi sticks go to the next winner; leftovers at the end of the game go to no one.
- *Introduces:* renchan, honba, riichi stick (as table money).
- *Depends on:* 7.1, 6.6, 5.1.
- *Visual:* a "table state" strip: round, honba count, sticks, all four scores; a button sequence the learner presses (dealer wins / draw tenpai / draw noten / other wins) and the strip updates (computed).
- *Check:* "South 2, 1 honba, a non-dealer wins 2,000 by ron. What is the winner's total?" 2,300 (`Pay`). Include sticks (`+1,000 each`).
- *Rules:* RULES.md §6, §7, §11.

**7.3 `learn-7-3-exhaustive-draws-and-tenpai-payments`**
- *Goal:* when the live wall is empty: tenpai players show hands; noten players pay 3,000 split among the tenpai (table in RULES.md §10); honba still count up; no abortive draws in WRC.
- *Introduces:* noten, tenpai payment (noten bappu), abortive draw (as "not used in WRC").
- *Depends on:* 7.2, 6.3.
- *Visual:* four hands at the end of a hand, learner marks each tenpai/noten; the payment table fills in from the count.
- *Check:* "2 noten, 2 tenpai. How much does each noten player pay?" 1,500 (RULES.md §10). Fixed table.
- *Rules:* RULES.md §10.

**7.4 `learn-7-4-seat-selection-and-game-length`**
- *Goal:* how seats are drawn (traditional draw, direct draw), and how a game ends: after the South round, or at the time limit with extra hands; no bankruptcy and no early-ending (agari yame) in WRC.
- *Introduces:* temporary East, time limit, all last.
- *Depends on:* 7.1, 7.2.
- *Visual:* the six-tile traditional draw as a short animation, and the direct draw as four face-down wind tiles to pick from.
- *Check:* "The dice roll is even: from which end do you deal the winds?" The even-number tile end (RULES.md §12). Also "If East wins the last hand while leading, does the game end?" No (no agari yame).
- *Rules:* RULES.md §12, §13.

### Module 8: Scoring a game

**8.1 `learn-8-1-points-and-placement`**
- *Goal:* each player starts at 30,000; the game ends with four scores; placements 1st–4th by score; WRC splits tied ranks (no seat priority).
- *Introduces:* placement, starting points, return points, tie (split).
- *Depends on:* 7.1, 7.4.
- *Visual:* a four-bar scoreboard; the learner drags a hand's payment to see the bars and ranks change (computed by `Standings`).
- *Check:* "Final scores 35,000 / 35,000 / 30,000 / 20,000: what are the placements?" 1st, 1st, 3rd, 4th (`Standings`).
- *Rules:* RULES.md §14, §15.

**8.2 `learn-8-2-uma-and-oka`**
- *Goal:* placement bonus (uma) and break-even (return points); oka is zero in WRC. Final score = (points − 30,000) / 1,000 + uma, shown in "P". Fixed uma +15/+5/−5/−15.
- *Introduces:* uma, oka, return points, P (hanchan score), fixed uma.
- *Depends on:* 8.1.
- *Visual:* a score-to-P converter with the four uma slots lighting up; a slider for each player's final points.
- *Check:* "41,200 in 1st: what is the hanchan score?" +26.2P (computed, RULES.md §14).
- *Rules:* RULES.md §14.

**8.3 `learn-8-3-why-placement-matters`**
- *Goal:* the uma means rank can matter more than raw points; a comeback often means passing exactly one player; ties split uma, so a tie is not a pass in the exam (EXAM.md part 4).
- *Introduces:* comeback, direct hit.
- *Depends on:* 8.2, 7.4, 6.6.
- *Visual:* a "behind 1st by 3,000" South 4 scoreboard with a hand-value slider; as the slider moves, the app (from `Solve`) shows which wins pass the leader and the P gained. This is the on-ramp to T5.
- *Check:* "Behind 1st by 3,000, no honba: what is the smallest non-dealer ron that takes sole 1st off the leader?" 1,600 (computed with the R3c solver; matches the R3c test, "behind 1st by 3,000").
- *Rules:* RULES.md §14, §15, §23.

---

## 3. Train track (advanced, WRPM exam)

Train modules are drills driven by the engine; they unlock after the Learn modules they use. Each lists its goal, the interactive visual, a check, the engine support that already exists, and the exam part it trains (EXAM.md §2). Difficulty levels climb inside each module.

**T1 `train.t1` Waits** *(exam part 3)*
- *Goal:* name every winning tile of a hand quickly and exactly, from simple shapes to full pure-flush (chinitsu) hands.
- *Needs:* Learn 6.1–6.3 (waits), 1.2 (four copies).
- *Levels:* (1) single-shape waits in 13 tiles, (2) two- and three-sided shapes, (3) chinitsu of one suit, 13 tiles, (4) **exam mode**: answer as ascending digits (`2345`), tiles you hold all four of are **not** waits (EXAM.md §2 part 3).
- *Visual:* `Hand` of 13 tiles; a number pad to enter waits (suit fixed), plus tile-tap entry; on review, the winning tiles drop in as ghosts with the sets drawn in (from `Decompose`).
- *Check:* "Enter every wait of `1112345678999m`" → `123456789` (nine gates); a hand holding all four copies of one candidate wait → that tile is left out (answer from `Waits`, not `StructuralWaits`).
- *Engine:* `Waits` (excludes a tile held ×4), `StructuralWaits`, random chinitsu hands via `randomComplete`-style generation (needs a public generator, to be added with the R12 trainer).

**T2 `train.t2` Hand scoring** *(exam part 2)*
- *Goal:* from a hand and situation, find yaku, han, fu, and the exact payments.
- *Needs:* Learn 6.4–6.7, 5.3, 7.1.
- *Levels:* (1) name the yaku, (2) han with dora/riichi/ura, (3) fu, (4) payments for one case, (5) **exam mode**: East 1, 0 honba, no riichi/dora, answer all four payments (dealer ron `xxxx`, dealer tsumo `xxxx all`, non-dealer ron `xxxx`, non-dealer tsumo `xxxx/xxxx`), (6) honba and riichi sticks, open hands, quads, yakuman, and liability.
- *Visual:* a hand with the winning tile marked and the seat/round/winning-type chips; an answer panel in the exam formats; after answering, the "fu receipt" and yaku list from the engine.
- *Check:* a generated hand (R4a `GenerateHand`) with the engine's key; the learner's answer is compared to `Pay.Exam()`.
- *Engine:* `Score`, `Pay`, `GenerateBatch` (answer keys always come from `Score`, never typed in).

**T3 `train.t3` Scoring table memorization** *(exam part 2, speed)*
- *Goal:* recall the base payments for common han/fu without a calculator.
- *Needs:* Learn 6.6.
- *Levels:* (1) mangan and above, (2) 30 fu column, (3) 40/50/60 fu, (4) 20/25 fu and the grayed cells, (5) full chart, timed.
- *Visual:* the official chart (RULES.md §4–5) as flashcards: han/fu given, enter dealer/non-dealer ron/tsumo; a heat map of weak cells after each session.
- *Check:* "3 han 40 fu, non-dealer tsumo" → `1300/2600`. Computed from `BaseValue` + `Pay`; the cell set is the 34 official cells from the R3a chart test.
- *Engine:* `BaseValue`, `Pay`, `handValues` (grayed cells).

**T4 `train.t4` Match rules** *(exam part 1)*
- *Goal:* the match procedures: seat selection methods, honba and renchan rules, exhaustive draw payments, tie-breaks, uma and oka.
- *Needs:* Learn 7.1–7.4, 8.1–8.2.
- *Levels:* (1) seat draw steps, (2) honba/renchan situations, (3) tenpai payment tables, (4) uma/oka calculations with ties, (5) game-length and time-limit questions.
- *Visual:* the seat-draw animation from 7.4 with step prompts; a table-state strip (round/honba/sticks/scores) that the learner updates after each described event.
- *Check:* "Two players tied for 1st: what uma does each get?" +10P each (RULES.md §15; computed by `Standings`).
- *Optional (owner decision, 2026-12-15):* **floating uma** as a non-WRC extension, labeled as such, shown only when an informal source is confirmed (RULES.md §17); no floating table is enabled by default.
- *Engine:* `Standings`, `GameState`, the §11 renchan logic (to be added in a later step if drills need hand-by-hand simulation).

**T5 `train.t5` Game-state awareness** *(exam part 4)*
- *Goal:* from the scores, round, honba, and sticks, find the minimum hand to reach a placement, or to minimize the uma loss.
- *Needs:* Learn 8.3, 6.6, 7.2; T2, T3.
- *Levels:* (1) tsumo only, (2) direct hit on the leader, (3) direct hit on the others (one shared answer), (4) all three, with ties-don't-count and the 60 fu limit (**exam mode**: South 4, non-dealer hero, answers `xxxx` or `xxxx/xxxx` before honba and sticks), (5) minimize uma loss, (6) hero is the dealer, other rounds and time-limit "final hand" positions.
- *Visual:* the four scores as bars with the round strip; hero highlighted; the answer panel takes han/fu or payment; after answering, a replay animates the points moving (from the solver's `Scores`).
- *Check:* the South 4 / behind-1st-by-3,000 scenarios from R3c's tests; answers always come from `Solve` (never hard-coded).
- *Engine:* `Solve`, `GenerateDrills` (R4b), `Standings`.

**T6 `train.t6` Exam-topic questions** *(exam part 1, plus strategy)*
- *Goal:* the multiple-choice side: rules and procedures, offense (efficiency, hand value), defense (safe tiles, reading discards), and push/fold decisions.
- *Needs:* all Learn modules; T4 for rules items.
- *Subtopics:* `train.t6.rules` (including **penalties**), `train.t6.offense`, `train.t6.defense`, `train.t6.pushfold`.
- *Visual:* `Hand` plus `DiscardPile`s for a decision position; for rules items, the relevant table or a seat diagram.
- *Check:* one multiple-choice question per subtopic; terms are used without inline definitions (the glossary is reference-only, CLAUDE.md).
- *Gaps (open):*
  1. **Penalties.** Exam part 1 tests penalty amounts and dead-hand consequences (EXAM.md §2), but RULES.md has no penalties section yet. The owner decided to add it in a later step (WRC Penalties 2025); `train.t6.rules` penalty questions are blocked until then.
  2. **Offense, defense and push/fold** are listed by CLAUDE.md but are strategy, not WRC rules. They need a cited source or are marked `needs_review`. R9b decides which sources to use; nothing is invented here.
- *Engine:* none required; positions may be built from `GenerateHand` and the tile model.

---

## 4. Dependency map

Lesson order is the unlock order (a single chain). The concept dependencies are:

| Lesson | Concept dependencies (all earlier) |
|---|---|
| 1.2 | 1.1 |
| 1.3 | 1.1 |
| 2.1 | 1.1, 1.2 |
| 2.2 | 2.1 |
| 2.3 | 2.2 |
| 2.4 | 2.1, 2.2 |
| 3.1 | 2.2 |
| 3.2 | 3.1 |
| 3.3 | 3.1, 1.2 |
| 4.1 | 2.2, 2.3 |
| 4.2 | 4.1 |
| 4.3 | 4.1, 3.2 |
| 4.4 | 4.3, 3.2 |
| 5.1 | 4.1, 2.4 |
| 5.2 | 2.4, 3.3 |
| 5.3 | 5.1, 4.1, 5.2 |
| 5.4 | 5.3, 3.3 |
| 5.5 | 5.2, 5.3 |
| 6.1 | 5.1, 2.1 |
| 6.2 | 6.1 |
| 6.3 | 6.1, 4.1 |
| 6.4 | 4.1, 5.1, 6.1, 2.3 |
| 6.5 | 6.4, 6.1 |
| 6.6 | 6.5, 4.3 |
| 6.7 | 6.6 |
| 7.1 | 5.3, 6.6 |
| 7.2 | 7.1, 6.6, 5.1 |
| 7.3 | 7.2, 6.3 |
| 7.4 | 7.1, 7.2 |
| 8.1 | 7.1, 7.4 |
| 8.2 | 8.1 |
| 8.3 | 8.2, 7.4, 6.6 |
| T1 | 6.1–6.3, 1.2 |
| T2 | 6.4–6.7, 5.3, 7.1 |
| T3 | 6.6 |
| T4 | 7.1–7.4, 8.1–8.2 |
| T5 | 8.3, 6.6, 7.2, T2, T3 |
| T6 | all Learn, T4 |

A validator (built with the content tooling, R6) must fail the build if any dependency has a later order number than its lesson, or if a lesson uses a glossary term before the lesson that introduces it.

---

## 5. Glossary coverage (CLAUDE.md term list)

Every term CLAUDE.md names for the glossary is introduced somewhere in the chain.

| Term | Introduced in |
|---|---|
| yaku | 4.1 |
| riichi | 5.1 |
| tanyao | 6.4 |
| ryanmen | 6.1 |
| sanmenchan | 6.2 |
| oya kaburi | 6.6 (term needs a source check; see lesson) |
| pao (liability) | 6.7 |
| honba | 7.2 |
| renchan | 7.2 |
| kandora | 4.4 (named), 6.5 (counted) |
| uradora | 4.4 (named), 5.1/6.5 (counted) |
| uma | 8.2 |
| oka | 8.2 |

---

## 6. Scope decisions and open points (for the owner)

1. **Added lessons (needs your OK).** CLAUDE.md lists eight modules but does not say where han, fu, payments and yakuman are taught, and T2/T3 assume them. I added **6.5 (han and fu), 6.6 (payments and limits) and 6.7 (yakuman and liability)** inside module 6, and 5.4 (furiten) and 5.5 (turn order) inside module 5. These keep the module list unchanged; say if you'd rather move any of them.
2. **Module 3 and parts of 5.2/5.4/5.5 lack a RULES.md source.** The wall, dead wall, discard-pile conventions, legal-call detail, the three furiten kinds, and the call time limit are not summarized in RULES.md. The R6/R7 content steps must cite WRC Rules 2025 first, or mark those items `needs_review`. RULES.md should gain a short "procedure" section in that step (not done here).
3. **Penalties** have no lesson and no RULES.md section yet (see T6). They are tested by the exam, so a module slot is needed once the penalties step happens.
4. **"Oya kaburi"** is a term from CLAUDE.md's glossary list. I did not find it in RULES.md or the WRC rules, so R8 must verify its meaning from a source before defining it; until then it is `needs_review`.
5. **Karaten** (6.3) stays behind a `needs_review` badge until you decide how the exam treats it (RULES.md §10, §20).
6. **Size:** 33 Learn lessons (3+4+3+4+5+7+4+3) and 6 Train modules. Each Learn lesson is meant to take a few minutes; R6 and R7 split the work at module 4/5.



> R6 note: lesson 4.1 was written as `learn-4-1-complete-vs-winning`, following WRC wording (valid hand = shape; winning hand = valid + yaku). Draw, discard and call are introduced in 2.4; wall, live wall and exhaustive draw in 3.1; 'safe tile' is deferred to 5.4.
> R7 note: dealer is introduced in 6.6 and seat/round wind in 6.4, noten in 6.3 (earlier than planned, because 6.4-6.6 use them); 7.1 teaches seats and rounds. The call time limit (5.5) is from WRC s8.1. 'Safe tile' and 'head bump' are not taught.
