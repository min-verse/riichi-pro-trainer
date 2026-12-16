# RULES: WRC ruleset reference

Status: **draft for owner review (R1 part 1)**. Researched 2026-12-15.
Ruleset id for engine configuration: `wrc-2025`.

This file is the source of truth for the engine. Every rule below is cited. Anything not stated by an official WRC document is labeled **needs_review** and collected in [§20](#20-needs_review-list). Ruleset options are listed as configuration in [§19](#19-engine-configuration-wrc-2025), not hard-coded.

## 0. Sources

| Key | Document | Version / date | URL |
|---|---|---|---|
| **[R]** | World Riichi Championship – Rules 2025 | footer `v20250526`; preface dated 25 May 2025 | https://worldriichi.org/s/WRC-Rules-2025-42fx.pdf |
| **[C]** | WRC 2025 Official Rules Clarification | 29 June 2025 | https://worldriichi.org/s/WRC_2025_Rules_Clarification.pdf |
| **[T]** | WRC Scoring Table 2025 (one-page chart) | 2025 | https://worldriichi.org/s/WRC-Scoring-Table-2025.pdf |
| **[O]** | WRC Optional Rules, Rule Book Extension 2022 (casual variants, **not** official play) | 21 June 2022 | https://worldriichi.org/s/WRC-Optional-Rules-2022.pdf |
| **[L]** | WRC rules download page. Lists "WRC Rules 2025" as current and 2022 as archive. | accessed 2026-12-15 | https://worldriichi.org/wrc-rules |
| [S] | "ウマの色々" (informal Japanese page on uma variants) | updated 2012-03-02 | https://suzume.hakata21.com/5zats/umatable.html |
| [W] | Japanese Wikipedia, "ウマ (麻雀)" | rev. 2024-12-29 | https://ja.wikipedia.org/wiki/ウマ_(麻雀) |

Citations look like `[R §10.3 p37]`. [S] and [W] are not rule documents. They are used only in [§17](#17-floating-uma-not-part-of-wrc), and everything taken from them is needs_review.

**License.** [R] and [O] are licensed CC BY-NC-SA 4.0 [R p5]. This file paraphrases them, with short quotes, and attributes them. If app content (lessons, questions) reproduces substantial rule text, the ShareAlike and NonCommercial terms apply. **needs_review**: the owner should decide whether that matters for deployment.

**Version notes.** 2025 is the current ruleset per [L]. The 2025 preface lists three key changes from 2022 [R §1 p5]:
1. Riichi is allowed with fewer than four tiles left in the live wall.
2. The limit for non-yakuman hands was raised to yonbaiman (same value as a single yakuman).
3. A new end-of-time procedure (see [§13](#13-game-length-and-end-of-game)).

Older study material based on WRC 2022 differs on these points. The clarification [C] corrects §8.4 of [R]: riichi **is** allowed when no tiles remain in the live wall.

---

## 1. Core rule points at a glance

Quoted or condensed from the Abstract [R §2 p6–7].

- Open tanyao (kuitan) and ato-zuke allowed. Swap-calling (kuikae) forbidden.
- Dora, ura dora, kan dora, and kan ura dora are used. **No red fives.**
- Tenpai renchan. Continuance counters (honba) are worth 300 points.
- Noten penalty is 3,000 points, divided among noten players.
- Start 30,000, break-even 30,000, **no oka**. Uma +15P / +5P / −5P / −15P, **split in case of tie**.
- **Only one winner**: double and triple ron are resolved by turn order (head bump).
- Call precedence: tsumo > ron (turn order) > first caller > triplet/quad > sequence.
- **No agari yame.** **No abortive draws.** No limit on the game continuing after four quads, but no fifth quad.
- Riichi is allowed below 1,000 points, while furiten, and with fewer than four tiles in the live wall (including none [C]).
- Leftover riichi deposits at the end of the hanchan go to no one.
- Liability (pao) for Big Dragons, Big Winds, and Four Quads only.
- **Kiriage mangan**: 4 han 30 fu and 3 han 60 fu are mangan.
- 13+ han without a yakuman yaku scores **yonbaiman** (same value as one yakuman, but does not stack).
- **No double yakuman for specific waits.** Different yakuman yaku do stack.
- Robbing a quad counts as ron. After a quad (rinshan) counts as tsumo and gets the 2 tsumo fu.
- Blessing of Man (renhou) is worth mangan, not cumulative.
- All Green is valid with or without the green dragon. Thirteen Orphans cannot rob a concealed quad.
- **No nagashi mangan.** Seven pairs is always 25 fu. Double-wind pair is 2 fu.
- Yakuless (keishiki) tenpai counts at exhaustive draw. No bankruptcy. No West round. No yakitori. No two-han minimum.

---

## 2. Yaku list

Closed = han when the hand is concealed. Open = han when the hand has called groups; "—" means the yaku requires a closed hand. Sources: [R §11.5 p44–49] and the annex yaku list [R §13.3 p52].

A closed hand won by ron is still closed. The last group or pair is treated as melded [R §11.5 p44]. Yaku are cumulative unless stated otherwise [R §11.5 p44].

### 1 han
| English (WRC) | Japanese | Closed | Open | Notes |
|---|---|---|---|---|
| Riichi | Riichi | 1 | — | |
| Unbroken | Ippatsu | 1 | — | Win before your next discard after riichi, with no calls or quad declarations in between (other riichi declarations don't break it). |
| Fully Concealed Hand | Menzen tsumo | 1 | — | Self-draw with a fully concealed hand. |
| Pinfu | Pinfu | 1 | — | Four sequences and a non-value pair, won on a two-sided wait. Always 20 fu tsumo / 30 fu ron. Lost if the winning tile is ambiguous [R §11.1]. |
| Twin Sequences | Iipeikou | 1 | — | |
| All Inside | Tanyao | 1 | 1 | Open allowed. |
| Value Honor | Yakuhai | 1 each | 1 each | Triplet or quad of a dragon, seat wind, or round wind. A double wind (seat = round) scores twice. |
| Robbing a Quad | Chankan | 1 | 1 | Only on a promoted quad. Concealed quads can't be robbed, even for kokushi. |
| After a Quad | Rinshan kaihou | 1 | 1 | Counts as tsumo (2 fu awarded). |
| Last Tile Draw | Haitei | 1 | 1 | Not combined with After a Quad if the last tile is a replacement tile. |
| Last Tile Claim | Houtei | 1 | 1 | |

### 2 han
| English (WRC) | Japanese | Closed | Open | Notes |
|---|---|---|---|---|
| Double Riichi | Daburu riichi | 2 | — | Riichi on your first discard, with no calls or concealed quads before. Doesn't combine with Riichi. |
| Seven Pairs | Chiitoitsu | 2 | — | Seven **different** pairs. Always 25 fu. |
| Full Straight | Ittsu | 2 | 1 | |
| Mixed Sequences | Sanshoku doujun | 2 | 1 | |
| Mixed Triplets | Sanshoku doukou | 2 | 2 | Triplets or quads. |
| All Triplets | Toitoi | 2 | 2 | |
| Three Concealed Triplets | Sanankou | 2 | 2 | Triplets or quads. |
| Three Quads | Sankantsu | 2 | 2 | |
| Common Ends | Chanta | 2 | 1 | Needs ≥1 sequence and ≥1 honor. |
| Common Terminals | Honroutou | 2 | 2 | Needs ≥1 terminal and ≥1 honor. Doesn't combine with Chanta. In practice it comes with toitoi or chiitoitsu ("add two han"). |
| Little Dragons | Shousangen | 2 | 2 | Plus 2 han from the two dragon triplets as yakuhai. |

### 3 han
| English (WRC) | Japanese | Closed | Open | Notes |
|---|---|---|---|---|
| Double Twin Sequences | Ryanpeikou | 3 | — | Doesn't combine with Iipeikou or Seven Pairs. The two twins may be identical. |
| Common Flush | Honitsu | 3 | 2 | Needs ≥1 suit tile and ≥1 honor. |
| Perfect Ends | Junchan | 3 | 2 | Needs ≥1 sequence. Doesn't combine with Chanta or Honroutou. |

### 5 han
| English (WRC) | Japanese | Closed | Open | Notes |
|---|---|---|---|---|
| Blessing of Man | Renhou | 5 (mangan) | — | Ron before your first draw, with no calls or concealed quads before. **Doesn't combine with other yaku or dora.** If the hand scores more without it, take the higher score. |

### 6 han
| English (WRC) | Japanese | Closed | Open | Notes |
|---|---|---|---|---|
| Perfect Flush | Chinitsu | 6 | 5 | Doesn't combine with Honitsu. |

### Yakuman (each worth one yakuman; different yakuman yaku stack)
| English (WRC) | Japanese | Closed only? | Notes |
|---|---|---|---|
| Blessing of Heaven | Tenhou | yes | East wins by tsumo on the initial deal, with no concealed quad before. |
| Blessing of Earth | Chihou | yes | Non-East wins by tsumo on their first draw, with no calls or concealed quads before. |
| Thirteen Orphans | Kokushi musou | yes | Any wait. Single yakuman even with the 13-sided wait. |
| Nine Gates | Chuuren poutou | yes | 1112345678999 plus one tile, same suit. Any wait (single yakuman). Invalid if a quad is declared. |
| All Green | Ryuuiisou | no | 2,3,4,6,8 bamboo and green dragon. Green dragon not required. |
| Four Concealed Triplets | Suuankou | yes | Must be won by tsumo, or by ron completing the **pair**. Single yakuman even on a pair wait. |
| Four Quads | Suukantsu | no | Liability may apply. |
| Perfect Terminals | Chinroutou | no | |
| All Honors | Tsuuiisou | no | |
| Big Dragons | Daisangen | no | Liability may apply. |
| Little Winds | Shousuushii | no | |
| Big Winds | Daisuushii | no | Single yakuman (no double). Liability may apply. |

**Not in WRC:** nagashi mangan (optional only [O Mod.3.2]), revealed/open riichi (optional only [O Mod.3.1]), red fives (optional only [O Mod.2.1]), local yaku, and double yakuman for specific waits [R §2 p7]. "Counted yakuman" is not a yakuman yaku (see §4).

**Highest-score rule:** if a hand can be read more than one way, the highest-scoring reading is always used [R §9.1 p34, §11 p39].

---

## 3. Fu (minipoints)

From [R §11.3 p43]. Fu are cumulative unless stated otherwise.

| Situation | Fu | Notes |
|---|---|---|
| Winning | 20 | |
| Seven pairs | 25 | Total, with nothing else added and no rounding. |
| Ron on a closed hand | 10 | |
| Tsumo | 2 | Not with pinfu. Given for After a Quad. |
| Edge wait (penchan) | 2 | Winning on the 3 of 1-2-3 or the 7 of 7-8-9. |
| Middle wait (kanchan) | 2 | |
| Pair wait (tanki) | 2 | |
| Open pinfu | 10 | An open hand with no fu besides the 20 for winning becomes 30 fu. |

| Group | Inside tiles (2–8) | Terminals / honors | Value honors | Double wind |
|---|---|---|---|---|
| Sequence | 0 | 0 | – | – |
| Melded triplet | 2 | 4 | 4 | 4 |
| Concealed triplet | 4 | 8 | 8 | 8 |
| Melded quad | 8 | 16 | 16 | 16 |
| Concealed quad | 16 | 32 | 32 | 32 |
| Pair | 0 | 0 | **2** | **2** |

- A triplet completed by the winning tile counts as **concealed on tsumo** and **melded on ron** [R §11.3].
- Only one wait bonus (edge, middle or pair) is scored. It depends on the group the winning tile completes, regardless of other possible waits [R §11.3]. Combined with the highest-score rule, the engine picks the reading that gives the most points.
- Round fu up to the next 10 (e.g. 32 → 40), except seven pairs (25) [R §11.2 p39].
- If the winning tile is ambiguous (the drawn tile was mixed into the hand), fu and yaku that depend on it are not scored. A concealed valueless tsumo then scores 1 han 20 fu [R §11.1 p39; T].
- A value-honor pair (dragon, seat wind, round wind) is 2 fu, and a double-wind pair is also 2 fu, not 4 [R §2 p7, §11.3].

---

## 4. Base points and limit hands

From [R §11.2 p39–40].

**Under 5 han:** base = fu × 2^(han + 2), capped at 2,000. **A base of 1,920 is rounded up to 2,000 (kiriage mangan).** So 4 han 30 fu and 3 han 60 fu are mangan [R §2 p7; T].

| Han | Name | Base |
|---|---|---|
| 5 (or capped) | Mangan | 2,000 |
| 6–7 | Haneman | 3,000 |
| 8–10 | Baiman | 4,000 |
| 11–12 | Sanbaiman | 6,000 |
| 13+ | **Yonbaiman** (counted; *not* a yakuman) | 8,000 |
| 1 yakuman | Yakuman | 8,000 |
| 2 / 3 / 4 yakuman | Double / Triple / Quadruple yakuman | 16,000 / 24,000 / 32,000 |

- Non-yakuman hands are limited to yonbaiman [R §9.1].
- Hands with several yakuman yaku score each one, but a counted 13+ han never adds a yakuman. 13 han plus one yakuman yaku = one yakuman [R §9.1, §11.2].
- Dora count 1 han each (also counted for each indicator pointing to the same tile). Dora are not yaku [R §3.5, §11.4].

### Kiriage variants
| Variant | 4h30 / 3h60, non-dealer | 4h30 / 3h60, dealer | Source |
|---|---|---|---|
| **WRC (kiriage on)** | ron 8,000; tsumo 2,000 / 4,000 | ron 12,000; tsumo 4,000 all | [R §11.2; T] |
| Without kiriage (base 1,920) | ron 7,700; tsumo 2,000 / 3,900 | ron 11,600; tsumo 3,900 all | Computed from the [R §11.2] formula with the 1,920 → 2,000 step removed. **needs_review**: no WRC document defines this variant. [O] says mangan rounding "should not be changed". |

### Counted yakuman variants
- **WRC:** 13+ han is yonbaiman (base 8,000) and doesn't stack with yakuman [R §11.2].
- **[O Mod.4.4]** (2022 optional, written when 2022 capped at sanbaiman): 13+ han becomes a "yakuman" with base 8,000. That is the same payment as WRC 2025.
- **[O Mod.4.5]**: no yakuman stacking (yakuman yaku are not cumulative).

---

## 5. Payments

From [R §11.2 p40] and [T]:
- **East (dealer) wins:** 2 × base from each opponent. On ron the discarder pays 6 × base.
- **Non-East wins:** 2 × base from East and 1 × base from each other player. On ron the discarder pays 4 × base.
- Each payment is rounded up to the next 100.
- Then add honba (§6) and riichi deposits (§7).

Tables below were **generated from the formula** (scratch script, not committed) and checked against every cell printed on the official chart [T]: 34 cell groups, 0 mismatches. "—" marks a cell that [T] grays out (not reachable under WRC). The engine must compute payments itself and never read them from this table.

### Dealer (East) wins: ron / tsumo (each opponent pays)
| Fu | 1 han | 2 han | 3 han | 4 han |
|---|---|---|---|---|
| 20 | — / 400 all | 2,000 / 700 all | 3,900 / 1,300 all | 7,700 / 2,600 all |
| 25 | — | 2,400 / — | 4,800 / 1,600 all | 9,600 / 3,200 all |
| 30 | 1,500 / 500 all | 2,900 / 1,000 all | 5,800 / 2,000 all | 12,000 / 4,000 all *(kiriage)* |
| 40 | 2,000 / 700 all | 3,900 / 1,300 all | 7,700 / 2,600 all | mangan |
| 50 | 2,400 / 800 all | 4,800 / 1,600 all | 9,600 / 3,200 all | mangan |
| 60 | 2,900 / 1,000 all | 5,800 / 2,000 all | 12,000 / 4,000 all *(kiriage)* | mangan |
| 70 | 3,400 / 1,200 all | 6,800 / 2,300 all | mangan | mangan |
| 80 | 3,900 / 1,300 all | 7,700 / 2,600 all | mangan | mangan |
| 90 | 4,400 / 1,500 all | 8,700 / 2,900 all | mangan | mangan |
| 100 | 4,800 / 1,600 all | 9,600 / 3,200 all | mangan | mangan |
| 110 | — | 10,600 / 3,600 all | mangan | mangan |

### Non-dealer wins: ron / tsumo (non-dealers pay – dealer pays)
| Fu | 1 han | 2 han | 3 han | 4 han |
|---|---|---|---|---|
| 20 | — / 200–400 | 1,300 / 400–700 | 2,600 / 700–1,300 | 5,200 / 1,300–2,600 |
| 25 | — | 1,600 / — | 3,200 / 800–1,600 | 6,400 / 1,600–3,200 |
| 30 | 1,000 / 300–500 | 2,000 / 500–1,000 | 3,900 / 1,000–2,000 | 8,000 / 2,000–4,000 *(kiriage)* |
| 40 | 1,300 / 400–700 | 2,600 / 700–1,300 | 5,200 / 1,300–2,600 | mangan |
| 50 | 1,600 / 400–800 | 3,200 / 800–1,600 | 6,400 / 1,600–3,200 | mangan |
| 60 | 2,000 / 500–1,000 | 3,900 / 1,000–2,000 | 8,000 / 2,000–4,000 *(kiriage)* | mangan |
| 70 | 2,300 / 600–1,200 | 4,500 / 1,200–2,300 | mangan | mangan |
| 80 | 2,600 / 700–1,300 | 5,200 / 1,300–2,600 | mangan | mangan |
| 90 | 2,900 / 800–1,500 | 5,800 / 1,500–2,900 | mangan | mangan |
| 100 | 3,200 / 800–1,600 | 6,400 / 1,600–3,200 | mangan | mangan |
| 110 | — | 7,100 / 1,800–3,600 | mangan | mangan |

Unreachable cells: 1 han 20 fu tsumo exists only for an ambiguous winning tile [T]. A 20 fu ron is normally impossible (closed ron gets +10, open pinfu gets +10). [T] still prints 2–4 han 20 fu ron values, and so do these tables. **needs_review**: confirm the intent with WRC.

### Limit hands
| Limit | Base | Dealer ron | Dealer tsumo | Non-dealer ron | Non-dealer tsumo |
|---|---|---|---|---|---|
| Mangan | 2,000 | 12,000 | 4,000 all | 8,000 | 2,000 / 4,000 |
| Haneman | 3,000 | 18,000 | 6,000 all | 12,000 | 3,000 / 6,000 |
| Baiman | 4,000 | 24,000 | 8,000 all | 16,000 | 4,000 / 8,000 |
| Sanbaiman | 6,000 | 36,000 | 12,000 all | 24,000 | 6,000 / 12,000 |
| Yonbaiman / Yakuman | 8,000 | 48,000 | 16,000 all | 32,000 | 8,000 / 16,000 |

Multiple yakuman multiply the base (16,000 / 24,000 / 32,000) [R §11.2].

### Liability payment (pao)
From [R §9.1.1 p34, §11.2.1–11.2.2 p41–42]:
- Applies only to **Big Dragons, Big Winds, and Four Quads**. It applies when a player feeds (by discard) the last triplet or quad while the others are visible (melded or concealed quad), and the fed player wins with that yakuman.
- **Tsumo:** the liable player pays the whole hand, including all honba.
- **Ron:** the liable player and the discarder split the yakuman equally. Only the discarder pays honba.
- **Multiple yakuman:** liability covers only the fed yakuman. Other yakuman are paid normally, and honba are paid once.
- No liability for feeding After a Quad.
- Worked examples (dealer, 1 honba) are in [R §11.2.2]: tsumo, A pays 48,300; ron off B, A 24,000 and B 24,300; and others. These are good engine test cases.

---

## 6. Honba (continuance counters)

From [R §3.5 p13, §9.1 p34, §9.4 p35, §11.2 p40]:
- **Added** after payment each time **East wins** or the hand ends in **any exhaustive draw** (whether or not East is tenpai).
- **All removed** when a player other than East wins.
- Each honba adds **+300 to a ron** (paid by the discarder) or **+100 from each payer on tsumo**.
- Honba don't affect noten payments [R §9.2].
- There is no two-han minimum at 5+ honba (that is an optional rule only, [O Mod.5.1]) [R §2 p7].

---

## 7. Riichi and riichi sticks

From [R §8.9 p29–30, §9.1, §9.2, §10.2; C item 1]:
- Declare on your turn with a closed tenpai hand: say "riichi", discard sideways, and pay a 1,000-point deposit.
- If the riichi discard is called for a group, the riichi stands and the next discard goes sideways. If the riichi discard is ronned, the riichi is void and the deposit is returned.
- Allowed **below 1,000 points** (score goes negative), **while furiten**, and **with fewer than four or zero tiles in the live wall** [R §8.9; C].
- After riichi, a concealed quad is allowed only if it uses the tile just drawn and changes neither the hand structure nor the wait (changing yaku is allowed) [R §8.9.1].
- Ura dora are revealed under every active dora and kan dora indicator, only if the winner declared riichi [R §8.13, §11.4].
- The **winner collects all riichi deposits** on the table. A player who called ron but lost precedence (head bump) does not get their own deposit back [R §9.1].
- After an exhaustive draw, deposits stay on the table for the next winner [R §9.2].
- **At the end of the hanchan, leftover deposits go to no one.** They are recorded but not added to any score [R §2, §10.2]. Check: the sum of scores plus deposits is 120,000, and the sum of hanchan scores plus remaining deposits is zero [R §10.3 p38].

---

## 8. Dora

From [R §2, §8.13 p33, §11.4 p44]:
- Initial dora, kan dora (one per quad, revealed before the quad-maker's discard for every quad type, whoever made it), ura dora and kan ura dora are used. No red fives.
- The dora is the next tile after the indicator. Suits wrap 9 → 1. Winds go E → S → W → N → E. Dragons go Green → Red → White → Green.
- No kan dora is revealed for a quad that is robbed.

---

## 9. Win, ron precedence and furiten (scoring-relevant)

- **One winner per hand.** In a double or triple ron, the caller closest to the discarder in turn order wins [R §8.2 p26].
- Furiten (permanent, temporary, riichi) blocks every ron, including robbing a quad. Tsumo is still allowed [R §8.11.2 p31].
- Robbing a quad counts as ron. A concealed quad can't be robbed [R §8.11.1].
- No sequence, triplet or quad calls when no tiles are left in the live wall. Winning calls are still allowed [R §8.4; C].
- At most four quads per hand. Play continues after the fourth [R §8.7].

---

## 10. Exhaustive draw and tenpai payments

From [R §9.2 p35]:
- Players declare tenpai or noten in order East, South, West, North. Tenpai hands are shown and noten hands hidden.
- A tenpai player may declare noten, **unless in riichi**.
- Yakuless (keishiki) tenpai counts [R §2 p7].

| Noten players | Each noten pays | Each tenpai receives |
|---|---|---|
| 0 | – | 0 |
| 1 | 3,000 | 1,000 |
| 2 | 1,500 | 1,500 |
| 3 | 1,000 | 3,000 |
| 4 | 0 | – |

- Not affected by honba. Riichi deposits stay on the table.
- **No nagashi mangan** [R §2 p7]. **No abortive draws** [R §9 p34].
- **needs_review:** [R] doesn't say whether a wait on tiles you hold all four of (karaten / "pure" zero-out wait) counts as tenpai. The engine should treat this as an open configuration question.

---

## 11. Renchan and seat rotation

From [R §9.5–9.6 p36]:
- **Dealer stays (renchan)** if East wins, or nobody wins and East is tenpai.
- **Seats rotate** if another player wins, or nobody wins and East is noten. South becomes East.
- A round ends when the initial East player becomes East again. East round, then South round, then the game is over.
- Honba are tracked separately (§6). An exhaustive draw with East noten still adds a honba even though the seats rotate.

---

## 12. Seat selection

From [R §6.2 p18–20]. The organizer announces one method for the whole event. An alternative is allowed if it is random and decided at the table. After the draw, South sits on East's right, West across, and North on East's left.

**Traditional draw** [R §6.2.1]:
1. Use one of each wind tile plus one odd and one even tile (usually 1 and 2 of circles).
2. One player shuffles them face down into a row of six.
3. The player opposite rolls two dice and counts off as for breaking the wall. This gives a **temporary East** seat, which gets the East marker.
4. Turn the tiles up and move the two number tiles to the outer ends of the row.
5. If the roll was even, start dealing winds from the even end; if odd, from the odd end. Give one wind to each player counter-clockwise, starting at temporary East.
6. Players move to their wind's seat relative to the temporary East seat.
7. Temporary East rolls two dice once more and counts counter-clockwise to find the **first East player**.

**Direct draw** [R §6.2.2]: shuffle the four wind tiles face down in a row of four. Each player picks one, with the shuffler picking last. Each player takes that wind's seat relative to East.

The hanchan starts in the East round. The wind marker goes to the right of the first East player [R §6.3].

---

## 13. Game length and end of game

From [R §5 p18, §9.6, §10 p37]:
- A **hanchan** is the East round plus the South round. **No West round.** The game ends after the South round's last dealer loses the deal [R §2, §9.6].
- **No agari yame:** if East wins the last hand while leading, play still continues as renchan [R §10].
- **No bankruptcy:** play continues with negative scores. The referee lends sticks and records the debt [R §9.3].
- **Time limit** (recommended 90 min, or 60 with automatic tables): when the gong sounds, finish the current hand and then play **one more**. If a hand has just ended, play **two more**. A hand "ends" at the win declaration, or for a draw at the last discard if nobody wins it. Hands after the gong are only played if the South round isn't over [R §10.1].
  - **Solver note:** under a time limit, the actual "all last" may come before South 4. Game-state drills must say which hand is final.

---

## 14. Scoring system: starting points, return, oka, uma

From [R §3.5 p13, §6.1 p18, §10.3 p37]:

| Setting | WRC value |
|---|---|
| Starting points | 30,000 |
| Return / break-even | 30,000 |
| Oka | **0** (none) |
| Uma (fixed) | 1st **+15P**, 2nd **+5P**, 3rd **−5P**, 4th **−15P** |
| Unit | 1P = 1,000 table points |

**Hanchan score** = (score − 30,000) / 1,000 + uma, **without rounding** [R §10.3]. Tournament score = sum of hanchan scores minus point penalties [R §3.5].

Example (computed from the formula): final 41,200 in 1st gives (41,200 − 30,000)/1,000 + 15 = **+26.2P**.

---

## 15. Tie-breaks

**Within a hanchan** [R §2, §10.3]: players on equal points **split the total uma for the tied ranks**. There is **no seat-order priority**. Example from [R]: two tied for 1st get +10P each, and 3rd and 4th still get −5P and −15P.
- **needs_review:** [R] gives only the two-way tie for first. The engine generalizes "average the uma of the tied ranks". [O Mod.4.1] confirms this for a three-way tie, keeping one decimal without rounding (+6.6P each with a 20/10 uma).

**Tournament ranking** [R §5 p18] (recommended tiebreakers, in order):
1. Most first places.
2. Fewest fourth places.
3. Highest-scoring hanchan.
4. Coin toss.

**Other rulesets:** many non-WRC rulesets break in-game ties by initial seat order. I found no official source for this, so it is **not** WRC and **needs_review** if the exam uses it.

---

## 16. Optional (non-WRC) variants from WRC's own extension

These come from [O] (2022), which is still linked as current on [L]. They are **not official WRC play**. Each is listed so the engine can support it as configuration.

| Option | Rule | Source |
|---|---|---|
| Red fives | One red five per suit, each worth 1 dora. Suggests raising uma to 30/10 or 20/10. | [O Mod.2.1] |
| Initial dora only | No ura dora or kan dora. Suggested uma 12/4. | [O Mod.2.2] |
| Alternative uma | Must sum to zero. Table: official +15/+5/−5/−15; with red fives +30/+10/−10/−30; without ura/kan dora +12/+4/−4/−12. | [O Mod.4.1] |
| Oka | Start 25,000, goal 30,000, oka 20,000 = 20P to the final winner. Tied winners split it (add uma and oka first, then split). | [O Mod.4.2] |
| Yakitori | Players who never won pay 9,000 each, shared among the others. Made before uma. | [O Mod.4.3] |
| Counted yakuman | 13+ han = yakuman (base 8,000). | [O Mod.4.4] |
| No yakuman stacking | | [O Mod.4.5] |
| Two-han minimum | At 5+ honba. Dora don't count. | [O Mod.5.1] |
| Abortive draws | Nine terminals, four winds, four riichi, four quads. Re-deal, add a honba, return riichi deposits. | [O Mod.5.2] |
| Bankruptcy | Game ends below zero. No riichi under 1,000. | [O Mod.5.3] |
| Nagashi mangan / Revealed riichi | See [O]. | [O Mod.3.1–3.2] |

[O] warns not to change minor points such as mangan rounding, tie resolution or yaku definitions.

---

## 17. Floating uma (not part of WRC)

**WRC has no floating uma.** Its uma is fixed and depends only on rank [R §10.3]. I found **no official league rulebook** giving a floating-uma table. The only tables found are on an informal page [S] with no organization named, and [W] describes sinking uma (沈みウマ) in prose only, with no numbers. [W] also says sinking uma has largely fallen out of use, except in three-player mahjong.

Definition from [S] and [W]: in a **floating uma** (浮きウマ / 浮沈ウマ) the uma depends on how many players finish **above the return points** (浮き = above, 沈み = below; base usually 30,000). For example, a top player who is the only one above base collects from three sunk players.

The one fully stated table in [S] is "七五三の五十" (points). **needs_review**: informal source, organization unknown.

| Players above base | 1st | 2nd | 3rd | 4th |
|---|---|---|---|---|
| 1 | +15,000 | −3,000 | −5,000 | −7,000 |
| 2 | +10,000 | +5,000 | −5,000 | −10,000 |
| 3 | +7,000 | +5,000 | +3,000 | −15,000 |

[S] lists other floating tables (浮沈ウマ, 沈みウマ, 123, 浮沈ビンタ), but some of their cells could not be read reliably from the page. They are left out rather than guessed.

**Engine decision:** support `uma.type = "floating"` as a lookup table keyed by number of players above return points (the existing schema `uma.table` already allows this). Ship with **no** floating table enabled until the owner confirms which exam or ruleset needs one (see R1 part 2, EXAM.md).

---

## 18. Other WRC details the engine needs

- Swap-calling (kuikae) is forbidden: no discarding the called tile, or the tile at the other end of a called sequence [R §8.3].
- A player may hold four identical tiles without declaring a quad [R §8.7].
- Chonbo resets the hand (not an end of hand, no honba). Penalties are in a separate document and out of scope here [R §9, §12; C item 2].

---

## 19. Engine configuration (`wrc-2025`)

Proposed defaults, all from the sections above:
```
starting_points: 30000      return_points: 30000      oka: 0
uma: { type: fixed, values: [15, 5, -5, -15] }   # in P (x1000)
uma_tie: split_average                            # no seat priority
kiriage_mangan: true        counted_limit_13plus: yonbaiman   # 8000 base, no yakuman stacking
yakuman_stacking: true      double_yakuman_waits: false
red_fives: false            ura_dora: true            kan_dora: true   kan_ura_dora: true
kuitan: true                kuikae: forbidden         multiple_ron: head_bump
honba_ron: 300              honba_tsumo_each: 100     noten_total: 3000
renchan: dealer_win_or_dealer_tenpai                  abortive_draws: none
nagashi_mangan: false       agari_yame: false         bankruptcy: false
leftover_riichi: unclaimed  riichi_below_1000: true   riichi_no_tiles_left: true
pao: [daisangen, daisuushii, suukantsu]
renhou: mangan_noncumulative   double_wind_pair_fu: 2
game_length: east_south     time_limit_extra_hands: per [R §10.1]
```

---

## 20. needs_review list

1. **License:** the ShareAlike and NonCommercial implications of reusing [R] text in app content (§0).
2. **No-kiriage values** are computed, not quoted from WRC (§4).
3. **20 fu ron cells:** [T] prints them although they look unreachable under WRC (§5).
4. **Karaten / zero-tile waits** at exhaustive draw: not addressed by [R] (§10).
5. **Three- and four-way ties:** [R] shows only a two-way example. Averaging is inferred and supported by [O] (§15).
6. **Seat-order tie-breaks** in other rulesets: no source found (§15).
7. **Floating uma:** informal source only, no league identified (§17).
8. **Which ruleset the "pro exam" actually uses** (WRC vs a Japanese pro league): to be settled in R1 part 2 (EXAM.md). If the exam uses a league ruleset (e.g. different uma, oka, red fives, seat tie-breaks), add a second ruleset config rather than editing `wrc-2025`.
9. **Rulebook revision:** [C] says an updated rulebook will incorporate it. On 2026-12-15 [L] still linked the `v20250526` file, so recheck [L] before shipping.

### Not verified at all
- Nothing in this file comes from memory alone. Each rule is from [R], [C], [T] or [O] as cited, except the items listed above.

---

## 21. Interpretations made by the engine (R3a) — needs_review

[R] does not settle every detail the scoring engine needs. These are the choices made in `api/engine` (step R3a). Each one is marked **needs_review** for the owner.

1. **Scope of R3a.** R3a implements every non-yakuman yaku in §2. Yakuman were added in R3b (see §22).
2. **Choosing between readings.** [R §9.1, §11] say "the highest-scoring possibility is always chosen". The engine compares the winner's total before honba and riichi sticks. On a tie it prefers more han, then more fu. A tie only changes the han and fu reported, never the payment. This matches EMA 2025 example 10, which reports the 40 fu reading of a hand that is mangan either way.
3. **Where the winning tile sits.** Every possible placement of the winning tile (pair, any sequence or triplet containing it) is a separate reading, which decides wait fu and pinfu [R §11.3].
4. **Double riichi counts as a riichi declaration** for ura dora [R §11.4] and ippatsu [R §11.5.1]. [R] says "declared riichi" without addressing double riichi. EMA 2025 §4.2.2 says double riichi "may be combined with Ippatsu".
5. **Renhou.** The engine trusts the caller's flag and checks only "ron" and "closed". Whether a dealer can ever qualify is left to the caller; [R] says "before their first draw". The renhou value (mangan, no dora) is compared with the hand's normal value and the higher one is kept [R §11.5.4].
6. **Twin sequences.** Three identical sequences give one iipeikou. Two pairs of identical sequences, including four identical sequences, give ryanpeikou [R §11.5.3: "either of different or the same numbers"].
7. **Pinfu with a concealed quad** is impossible, because a quad is not one of the "four sequences" [R §11.5.1].
8. **Ambiguous winning tile** [R §11.1] (drawn tile mixed into the hand) is not modeled. The engine always knows the winning tile.

Test sources used for R3a, with their rule differences, are documented in `api/engine/score_sourced_test.go`. The ja.wikipedia §6 examples are scored *without* kiriage, so they are checked both ways.

---

## 22. Interpretations made by the engine (R3b) — needs_review

These are the choices made in `api/engine` (step R3b: yakuman, liability, special fu). Each one is marked **needs_review**.

1. **A yakuman replaces everything else.** When any reading has a yakuman yaku, that reading scores only its yakuman (base 8,000 each). Other yaku and dora are ignored [R §11.2]. If a yakuman reading and a 13+ han reading have the same value, the engine reports the yakuman, because only a real yakuman can carry liability [R §11.2.2 example 5].
2. **No double yakuman for waits.** Thirteen-sided kokushi, nine-sided chuuren, and suuankou on a pair wait each count as one yakuman [R §2 p7]. Big winds is also one yakuman. Different yakuman yaku stack; for example, suuankou + suukantsu is a double yakuman.
3. **All Honors as seven pairs.** [R §11.5.6] defines All Honors as "a hand composed entirely of honor tiles". It doesn't exclude seven pairs, so seven pairs of honors scores All Honors. Some rules call this hand "big seven stars", a local yakuman that isn't in WRC; the engine scores it as one yakuman. All Green and Perfect Terminals can't be seven pairs, because there are too few tile kinds.
4. **Suuankou by ron.** A triplet completed by ron isn't concealed, so a shanpon ron never makes suuankou. Only tsumo, or ron on the pair, does [R §11.5.6].
5. **Tenhou and chihou.** The engine trusts the caller's flag. It rejects the flag unless the win is a tsumo with no melds and no riichi by the winner, on the dealer seat for tenhou and a non-dealer seat for chihou. Before the first draw, a riichi declaration or a quad is impossible anyway.
6. **Little winds vs big winds.** Four wind triplets give only big winds, not little winds as well.
7. **Liability (pao).** The caller states who is liable and which yakuman was fed; the engine doesn't track the call history. Payments follow [R §11.2.1]: the winner's total is unchanged, only who pays moves.
   - **Ron where the liable player is also the discarder:** [R] doesn't cover this. The engine has that player pay the whole hand.
   - **Liable non-dealer, multi-yakuman tsumo:** for the other yakuman each player pays their normal share, so the dealer pays double. [R] only gives examples where the winner is the dealer.
   - **Fed yakuman not scored:** if the stated yakuman isn't in the scored hand, the engine returns an error rather than ignoring the liability.
8. **WRC liability example 5:** the figure shows "dora: 1s 8s" without saying whether these are the indicators or the dora themselves. The stated result (one yakuman, 48,300) holds either way.
9. **Double-wind pair fu is a rule option.** WRC uses 2 fu [R §11.3]. The engine also supports 4 fu, used only to reproduce Japanese sources that score 4 (ja.wikipedia's 110 fu examples).
10. **Fu for yakuman hands** is still computed and reported (thirteen orphans: 0), but it never affects the payment. ja.wikipedia's double-yakuman example gives 170 fu, and the engine matches it.
11. **Local yaku are not recognized** (chariot, thirteen unconnected tiles, three or four chained triplets, and others). A chariot hand scores as chinitsu with ryanpeikou; a thirteen-unconnected-tiles hand is not a complete hand.

---

## 23. Game-state model and requirements solver (R3c): assumptions — needs_review

`api/engine/gamestate.go` and `solver.go`. [X] = the WRPM 2025 Practice Exam A, as cited in EXAM.md (part 4 instructions). Rule values come from §5, §6, §11, §13–15, and §17. The items below are the engine's own choices, not stated in [R].

**Game-state model**
1. **Players p1–p4** are fixed for the match, and p1 started as East. In hand *n* of a round the dealer is p*n* [R §9.6]. The model rejects a dealer that doesn't match the hand number.
2. **Scores already have riichi sticks deducted.** The sticks on the table are listed separately. The hero isn't assumed to declare riichi in the solved hand.
3. **Standings "if the game ended now"** use the current scores, and sticks left on the table go to no one [R §9.3, §1]. This is the baseline for the uma change.
4. **Ties.** The default is WRC: tied players split the uma (and oka) of the ranks they share [R §10.3], for any number of tied players (see §15, needs_review). The split uma is kept unrounded. The [O Mod.4.1] truncation to one decimal is not applied; WRC's own uma values never need it. Seat order (p1 first) is offered as a **non-WRC** option.
5. **Oka** = (return − starting) × 4, paid to 1st and split if 1st is tied. WRC oka is 0.
6. **Floating uma** picks the uma row by the number of players **at or above** the return points. "Exactly at return" counts as floating; neither [S] nor [W] says which way it goes. No floating table is shipped (§17). A missing row is an error.

**Solver**
7. **All last:** the solver assumes the game ends right after the hand. When the hero is the dealer, WRC continues play after a dealer win (no agari yame [R §10]); the solver still reports the position right after that hand.
8. **The hero wins the hand.** Only tsumo, and ron from each opponent, are solved. Draws (tenpai payments), other players' wins and liability payments are not modeled.
9. **Hand values considered**, cheapest first: every han/fu cell from 1–4 han and 20–110 fu, then mangan, haneman, baiman, sanbaiman, and one yakuman (or 13+ han). Combinations that can't occur are left out, matching the grayed cells of the WRC chart:
   - 20 fu: tsumo only, and 2+ han (pinfu tsumo).
   - 25 fu: 2+ han by ron; 3+ han by tsumo (seven pairs plus menzen tsumo).
   - 1 han 110 fu: only by ron with a 4-fu double-wind pair, which WRC doesn't use (ja.wikipedia 麻雀の得点計算 §110符以上).
   - Multiple yakuman are not considered: one yakuman is the largest hand.
10. **"Minimum hand"** is the smallest payment that meets the goal. Among hands paying the same, it is the one with the fewest han, then the fewest fu. For example, 3 han 60 fu is reported for a kiriage mangan rather than 4 han 30 fu. For 5+ han, fu is reported as 0 (it doesn't matter).
11. **Reported payment** is before honba and sticks, as the WRPM exam asks [X]. Honba and sticks are always included when checking whether the goal is reached.
    - Ron: the discarder pays the honba (300 each) and the hero collects all sticks.
    - Tsumo: each payer pays 100 per honba, and the dealer pays the double share.
12. **Reach-placement goal:** the hero must not be behind any player. A tie at the target placement counts only if `TiesCount` is set; the WRPM exam says "ties do not count" [X]. With ties counting, WRC tied players share the placement. `MaxFu` limits fu (the exam uses 60 [X]). It applies only to hands under 5 han.
13. **Minimize-uma-loss goal:** for each way of winning, the solver finds the best uma + oka any single win can give, then the cheapest hand that reaches it. If no win improves on the current uma + oka, that way is reported as not reachable.
14. **Uma change** = the hero's uma + oka after the hand minus the hero's uma + oka if the game ended now (item 3). The raw point change is in the scores after the hand, not in this figure.
15. **Exam "direct hit on the others"** is one shared answer [X]. The solver answers each opponent separately; the trainer can group the non-leaders when they match.

**Game-state generator (R4b, `api/engine/gamegen.go`), also needs_review**

16. **Final hand before South 4.** States before South 4 are presented as the last hand because the time limit has passed [R §10.1, see §13]. They are flagged `FinalByTimeLimit`, because the solver always treats the hand as the final one (item 7).
17. **Realistic scores** come from replaying random past hands from the starting points: one per hand so far, plus the honba and up to two more.
    - Wins pay real WRC payment values, mostly below mangan.
    - Exhaustive draws pay the 3,000 noten penalty (§10).
    - Past honba and riichi are not replayed, so scores stay in hundreds and every transfer is zero-sum.
    - The riichi sticks on the table are then taken from random players. So scores + 1,000 × sticks = 4 × starting points.
18. **Weights** are a design choice, not from any source:
    - Hands E1…S4 are drawn in the ratio 1:1:1:2:3:4:6:12.
    - Honba 0–4 and sticks 0–2 match the ranges in the WRPM practice exam [X], with 0 most likely.
    - Goals:
      - **Default mode:** mostly 1st place. Sometimes one place up, sometimes with ties counting, and half of them with the 60 fu limit. About 1 in 5 are minimize-uma-loss.
      - **Exam mode:** always South 4, a non-dealer hero, sole 1st, and at most 60 fu.
19. **Skipped drills:** the generator skips a drill where the hero already meets the goal, or where no way of winning can reach it.
