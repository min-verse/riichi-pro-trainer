# Riichi Astrology: Yaku Zodiac Spec

A fun feature for the Riichi Pro Trainer. Entertainment only. Sun, moon, and rising signs are read off a custom 38-sign wheel where each sign is a yaku and each yaku's share of the year depends on how rare it is.

## 1. The 38 yaku used

There is no single official count of yaku, so this spec fixes the list at 38: 26 regular yaku (yakuhai counted as one entry) and 12 yakuman. Left out: renhou (not used in all rulesets) and nagashi mangan (not a true yaku). Swap entries by editing the data file; the day allocations are the only thing to rebalance.

Regular (26): Riichi, Double Riichi, Ippatsu, Menzen Tsumo, Tanyao, Pinfu, Iipeikou, Yakuhai, Haitei Raoyue, Houtei Raoyui, Rinshan Kaihou, Chankan, Sanshoku Doujun, Ittsu, Chanta, Chiitoitsu, Toitoi, Sanankou, Sanshoku Doukou, Sankantsu, Honroutou, Shousangen, Honitsu, Junchan, Ryanpeikou, Chinitsu.

Yakuman (12): Kokushi Musou, Suuankou, Daisangen, Shousuushii, Daisuushii, Tsuuiisou, Chinroutou, Ryuuiisou, Chuuren Poutou, Suukantsu, Tenhou, Chiihou.

## 2. Sun sign mapping (non-leap year; 365 days)

Rule for leap years: boundaries are fixed by month and day, and Feb 29 belongs to Pinfu.

Rarity tiers are judgment calls from general play experience, not computed statistics. If you want data-driven spans, have Claude Code import published win-frequency stats and rerun the allocation.

| # | Sign (yaku) | Dates | Days | Tier | Start longitude (approx) |
|---|---|---|---|---|---|
| 1 | Riichi | Jan 1 - Jan 18 | 18 | Very common | 281.1 deg |
| 2 | Tanyao | Jan 19 - Feb 4 | 17 | Very common | 299.5 deg |
| 3 | Chuuren Poutou | Feb 5 - Feb 7 | 3 | Rare yakuman | 316.8 deg |
| 4 | Menzen Tsumo | Feb 8 - Feb 23 | 16 | Very common | 319.8 deg |
| 5 | Pinfu | Feb 24 - Mar 11 | 16 | Very common | 335.9 deg |
| 6 | Ippatsu | Mar 12 - Mar 26 | 15 | Very common | 352.0 deg |
| 7 | Daisangen | Mar 27 - Mar 30 | 4 | Common yakuman | 6.9 deg |
| 8 | Yakuhai | Mar 31 - Apr 15 | 16 | Very common | 10.8 deg |
| 9 | Iipeikou | Apr 16 - Apr 29 | 14 | Common | 26.6 deg |
| 10 | Chiitoitsu | Apr 30 - May 13 | 14 | Common | 40.2 deg |
| 11 | Suuankou | May 14 - May 18 | 5 | Common yakuman | 53.8 deg |
| 12 | Sanshoku Doujun | May 19 - Jun 1 | 14 | Common | 58.6 deg |
| 13 | Ittsu | Jun 2 - Jun 14 | 13 | Common | 72.0 deg |
| 14 | Honitsu | Jun 15 - Jun 28 | 14 | Common | 84.5 deg |
| 15 | Tsuuiisou | Jun 29 - Jul 2 | 4 | Common yakuman | 97.8 deg |
| 16 | Toitoi | Jul 3 - Jul 15 | 13 | Common | 101.6 deg |
| 17 | Chanta | Jul 16 - Jul 27 | 12 | Moderate | 114.0 deg |
| 18 | Sanankou | Jul 28 - Aug 8 | 12 | Moderate | 125.5 deg |
| 19 | Shousuushii | Aug 9 - Aug 11 | 3 | Rare yakuman | 137.0 deg |
| 20 | Double Riichi | Aug 12 - Aug 22 | 11 | Moderate | 139.8 deg |
| 21 | Haitei Raoyue | Aug 23 - Sep 2 | 11 | Moderate | 150.4 deg |
| 22 | Houtei Raoyui | Sep 3 - Sep 13 | 11 | Moderate | 161.1 deg |
| 23 | Kokushi Musou | Sep 14 - Sep 18 | 5 | Common yakuman | 171.7 deg |
| 24 | Rinshan Kaihou | Sep 19 - Sep 29 | 11 | Moderate | 176.6 deg |
| 25 | Junchan | Sep 30 - Oct 10 | 11 | Moderate | 187.4 deg |
| 26 | Chinitsu | Oct 11 - Oct 21 | 11 | Moderate | 198.2 deg |
| 27 | Ryuuiisou | Oct 22 - Oct 24 | 3 | Rare yakuman | 209.2 deg |
| 28 | Shousangen | Oct 25 - Nov 3 | 10 | Uncommon | 212.1 deg |
| 29 | Sanshoku Doukou | Nov 4 - Nov 13 | 10 | Uncommon | 222.1 deg |
| 30 | Honroutou | Nov 14 - Nov 23 | 10 | Uncommon | 232.2 deg |
| 31 | Chinroutou | Nov 24 - Nov 26 | 3 | Rare yakuman | 242.3 deg |
| 32 | Ryanpeikou | Nov 27 - Dec 6 | 10 | Uncommon | 245.3 deg |
| 33 | Sankantsu | Dec 7 - Dec 15 | 9 | Uncommon | 255.5 deg |
| 34 | Chankan | Dec 16 - Dec 24 | 9 | Uncommon | 264.6 deg |
| 35 | Daisuushii | Dec 25 - Dec 26 | 2 | Very rare yakuman | 273.8 deg |
| 36 | Chiihou | Dec 27 - Dec 28 | 2 | Very rare yakuman | 275.8 deg |
| 37 | Suukantsu | Dec 29 | 1 | Very rare yakuman | 277.8 deg |
| 38 | Tenhou | Dec 30 - Dec 31 | 2 | Very rare yakuman | 278.9 deg |

Start longitude is the Sun's approximate ecliptic longitude at noon UTC on the start date in reference year 2001 (low-precision formula). Claude Code must recompute and test it. Moon and rising signs use these boundaries.

### The arithmetic problem with 10-12 days

With 12 yakuman held to 1-5 days (about 37 days total), the 26 regular yaku must cover about 328 days: an average of 12.6 each. So a hard cap of 12 days on the common yaku is impossible while rarer ones also shrink. This mapping lets the most common run 15-18 days and the least common regular yaku 9-10.

## 3. One wheel for sun, moon, and rising

Treat the 38 spans as arcs of the ecliptic (the zodiac circle, 0-360 degrees). Each arc starts at the Sun's longitude on its start date and ends where the next begins. Then:

- Sun sign: look up the birth date in the table above (calendar lookup, simplest and exact).
- Moon sign: find which arc contains the Moon's ecliptic longitude at the birth instant.
- Rising sign: find which arc contains the Ascendant's ecliptic longitude at the birth instant and place.

Because the arcs come from the Sun's own motion, a person's sun sign by date and by longitude agree to within about a day.

## 4. Moon sign: proposals

The Moon moves about 13 degrees per day and circles the whole wheel in about 27.3 days, so it spends about 18 hours in an average 18-degree arc and about an hour in a 1-degree arc like Suukantsu.

**Option A (recommended): real astronomy.** Compute the Moon's geocentric ecliptic longitude at the birth instant (UTC). A low-precision lunar series (Meeus, Astronomical Algorithms, ch. 47 abridged) gives about 0.3 degree accuracy, which is plenty. Then find the containing arc. Needs birth date, time, and time zone. Swiss Ephemeris is the usual professional library but carries AGPL/commercial licensing, so check the license before using it; implementing the abridged series directly in Go avoids that.

**Option B (simple fun mode): phase-based.** Moon age = days since the last new moon (mod 29.53). Map age/29.53 onto the 365-day wheel and read the sign from the date table. No ephemeris needed, but it is not real astrology and it ignores time of day.

**Option C: hybrid.** Use Option A when a birth time is given; when it isn't, show the range: at noon the moon can be up to about 6.5 degrees off, so the app can say 'your moon is in X or Y'.

## 5. Rising sign: proposal

Needs exact birth time, latitude, longitude, and the time zone in effect at the birth place on that date.

1. Convert local birth time to UTC (IANA time zone database; historical offsets matter).
2. Compute Julian Date, then Greenwich Mean Sidereal Time (GMST).
3. Local sidereal time in degrees: RAMC = (GMST + east longitude) mod 360.
4. Obliquity of the ecliptic: eps is approximately 23.439 degrees (use the date-dependent value for accuracy).
5. Ascendant longitude: ASC = atan2( cos(RAMC), -( sin(RAMC) * cos(eps) + tan(lat) * sin(eps) ) ), in degrees, normalized to 0-360. Verify the quadrant against a trusted chart calculator in tests.
6. Find the containing arc.

Notes: the Ascendant sweeps the whole wheel in about 24 hours, so rare signs are tiny windows (Suukantsu is roughly a 4-minute window), which makes the rising sign very sensitive to birth time. Near the polar circles (|lat| above roughly 66 degrees) the formula breaks down; show a friendly message there. For location, use an offline city list (for example GeoNames cities) plus a time-zone lookup so birth data never goes to a third-party service, or let the user pick the UTC offset manually.

## 6. Privacy and framing

- Birth time and place are personal data. Compute in the browser, or in a stateless Go endpoint that logs nothing. Do not store them by default.
- Label it clearly as for fun, not real astrology or advice.
- Keep blurbs playful and kind: every shadow line is a quirk, not an insult.

## 7. Personality blurbs

Fields: keywords (used for the rising-sign line, 'first impression'), core (used for the sun sign), shadow (used for the moon-sign line, 'under stress or in private'). The moon and rising copy can be generated from these fields by template.

### 1. Riichi
- Keywords: methodical, patient, committed
- Core: You plan quietly, commit once, and then trust the process. People rely on your calm focus.
- Shadow: Once you declare, you can't change course, and you can be rigid about it.

### 2. Tanyao
- Keywords: easygoing, unfussy, grounded
- Core: You keep it simple. Nothing extreme, no loose ends, and you're content with a modest, steady life that doesn't need much to be happy.
- Shadow: With few big wants you can drift, and others may mistake your contentment for a lack of ambition.

### 3. Chuuren Poutou
- Keywords: serene, pure, devoted
- Core: Nine Gates: one suit in perfect balance. You are calm and devoted, almost monk-like, with a hidden harmony.
- Shadow: It only works when everything is pure, so you shy away from compromise.

### 4. Menzen Tsumo
- Keywords: independent, self-made, private
- Core: You win on your own draw and keep your door closed. You'd rather earn it yourself than lean on anyone.
- Shadow: Asking for help feels like losing.

### 5. Pinfu
- Keywords: warm, welcoming, reliable
- Core: Open and honest, no tricks: you build everything from plain sequences and leave your wait wide open. Friends know exactly what they're getting, and it's good.
- Shadow: You can play it too safe and undersell yourself because you don't chase flash.

### 6. Ippatsu
- Keywords: instinctive, quick, well-timed
- Core: You strike within one fast go-around. Great instincts, great timing, and you thrive when things move quickly.
- Shadow: You can lean on luck and get impatient when the moment doesn't come right away.

### 7. Daisangen
- Keywords: commanding, charismatic, sovereign
- Core: All three dragons: you lead naturally and people follow.
- Shadow: Domineering, and you may expect others to carry your burdens (hello, pao).

### 8. Yakuhai
- Keywords: loyal, principled, dutiful
- Core: You know your role, whether dragon, seat wind, or round wind, and you play it with pride. You hold to your values.
- Shadow: Duty can turn into stubbornness when circumstances change.

### 9. Iipeikou
- Keywords: neat, symmetrical, tidy-minded
- Core: You like things in matching pairs and clean repetition, and you quietly build comfort out of small, orderly doubles.
- Shadow: A perfectionist streak, and you keep your hand closed to protect the tidy arrangement.

### 10. Chiitoitsu
- Keywords: unconventional, collector, paired-up
- Core: You skip the standard path: seven pairs, seven little partnerships. You collect friends and interests, and you love a good duo.
- Shadow: You need every piece to find its partner, and you can fixate on one narrow wait.

### 11. Suuankou
- Keywords: stoic, self-sufficient, formidable
- Core: Four hidden triplets: a fortress built entirely on your own. Quiet and powerfully capable.
- Shadow: Closed off, and you can end up waiting on a single tile.

### 12. Sanshoku Doujun
- Keywords: pattern-seeking, harmonizing, bridge-building
- Core: You see the same shape in three different places and connect them. A natural bridge between groups.
- Shadow: Obsessed with symmetry and coincidence; you can chase a pattern that isn't there.

### 13. Ittsu
- Keywords: goal-oriented, direct, steady
- Core: You walk one clear road from 1 to 9. Ambitious, straightforward, and sure of where you're heading.
- Shadow: Tunnel vision: you resent detours.

### 14. Honitsu
- Keywords: devoted, focused, themed
- Core: One suit plus honors: you pick a lane and commit. Deep expertise and strong taste.
- Shadow: Predictable to others and narrow in your tastes.

### 15. Tsuuiisou
- Keywords: traditional, old-soul, aristocratic
- Core: Only honors: you have rarefied tastes, respect tradition, and carry an old-world dignity.
- Shadow: Aloof, and unimpressed by the ordinary.

### 16. Toitoi
- Keywords: steadfast, blunt, tough
- Core: Triplet after triplet: you are dependable, direct, and hard to move. You build with solid pieces and brute strength.
- Shadow: Inflexible, and sometimes a bulldozer.

### 17. Chanta
- Keywords: adventurous, edge-dwelling, restless
- Core: Every set touches an edge. You live on the borders of things and are comfortable near extremes without going all the way.
- Shadow: You never quite settle in the middle.

### 18. Sanankou
- Keywords: guarded, quietly strong, secretive
- Core: Three hidden triplets: you keep your strength out of view, steady and private until it counts.
- Shadow: Hard to know, and slow to share.

### 19. Shousuushii
- Keywords: adaptable, wandering, free
- Core: Three winds and a wind pair: you go wherever the wind takes you and feel at home anywhere.
- Shadow: Scattered, and slow to commit to a direction.

### 20. Double Riichi
- Keywords: bold, fearless, fast
- Core: You declare on the very first turn. You commit instantly and never second-guess a head start.
- Shadow: You act before you've seen the whole table.

### 21. Haitei Raoyue
- Keywords: patient, late-blooming, a finisher
- Core: You win with the last tile in the wall. You outlast everyone and shine at the very end.
- Shadow: A slow starter who leaves things to the final moment.

### 22. Houtei Raoyui
- Keywords: opportunistic, resourceful, well-timed
- Core: You win off the very last discard. You're resourceful and profit when others let their guard slip at the end.
- Shadow: You can depend on other people's timing.

### 23. Kokushi Musou
- Keywords: all-in, competitive, lone wolf
- Core: Thirteen Orphans: you collect the extremes and bet everything on a long shot. Competitive, and ready to risk it all.
- Shadow: You ignore defense and can end up isolated.

### 24. Rinshan Kaihou
- Keywords: resilient, bold, lucky-after-risk
- Core: You pay a price (a kan), then draw a win from the dead wall. You turn investments and setbacks into breakthroughs.
- Shadow: A gambler's streak, and the costs add up.

### 25. Junchan
- Keywords: disciplined, principled, edgy
- Core: Terminals in every set and not a single honor: pure of purpose and unimpressed by frills. You hold a high standard.
- Shadow: A hard-liner who is difficult to please.

### 26. Chinitsu
- Keywords: pure, devoted, single-minded
- Core: A whole hand in one suit: you pour yourself into one craft, passion, or person.
- Shadow: A one-note obsession, with no backup if it fails.

### 27. Ryuuiisou
- Keywords: fresh, natural, growth-minded
- Core: All green: a nature lover, a grower, and a renewer, with a vivid, unmistakable color.
- Shadow: A narrow palette: you only thrive in the right conditions.

### 28. Shousangen
- Keywords: ambitious, regal-in-training, bold
- Core: Two dragon triplets and a dragon pair: you aren't the ruler yet, but you're clearly in the royal court.
- Shadow: So near the throne that you get restless about it.

### 29. Sanshoku Doukou
- Keywords: synchronistic, loyal-circled, fated
- Core: The same triplet in three suits: you attract coincidences and cherish a tight, matching circle.
- Shadow: Superstitious, and you read fate into everything.

### 30. Honroutou
- Keywords: extreme, solitary, tough
- Core: Only terminals and honors: you live at the extremes and on the fringes, and you're unbothered by being the outsider.
- Shadow: All-or-nothing, and sometimes isolated.

### 31. Chinroutou
- Keywords: uncompromising, stoic, elemental
- Core: Only terminals: no frills, no honors, no half-measures. Hard, honest, and enduring.
- Shadow: Unyielding.

### 32. Ryanpeikou
- Keywords: meticulous, double-checking, polished
- Core: Two matched pairs of sequences: you notice every detail and then notice it again. Your work is immaculate.
- Shadow: A bottomless perfectionist, and very private.

### 33. Sankantsu
- Keywords: lavish, high-investing, expansive
- Core: Three kans: you invest big, build big, and own a lot, and it's all on display.
- Shadow: Overextended, and exposed to everyone else's gains.

### 34. Chankan
- Keywords: sharp-eyed, opportunistic, quick
- Core: You watch what everyone else does and pounce the instant someone reveals their plan: robbing the kan.
- Shadow: You take advantage of others' moves and can be suspicious of everyone at the table.

### 35. Daisuushii
- Keywords: worldly, expansive, dominant
- Core: All four winds: you hold every direction and sit at the center of everything.
- Shadow: Overbearing: you dominate the room and others pay for it (pao again).

### 36. Chiihou
- Keywords: quietly fortunate, humble, grounded
- Core: Earthly Blessing: you win on your first draw without the dealer's advantage. Your luck arrives early and you carry it humbly.
- Shadow: You might not realize how lucky you've been.

### 37. Suukantsu
- Keywords: devious, daring, hoarding
- Core: Four kans: you gather everything and play for a bigger prize than anyone sees, which makes you daring and a little sly.
- Shadow: You risk it all, and the table might call the whole thing off.

### 38. Tenhou
- Keywords: blessed, fortunate, golden
- Core: Heavenly Blessing: you win on the first deal as dealer. Things just go your way, and you seem born into good fortune.
- Shadow: You never learned how to lose.

## 8. Build steps to add after R14 (Riichi Pro Trainer runbook)

Prefix each prompt with: Read CLAUDE.md and PROGRESS.md, do only this step, commit after each sub-task, tick PROGRESS.md, update Stopped at.

**A1 [MODEL: SONNET] Data and date lookup**
```
Create data/zodiac/yaku-zodiac.json from docs/ASTROLOGY.md (this file): id, name, start month/day, days, tier, start longitude, keywords, core, shadow. Implement a sun-sign lookup by month and day (Feb 29 belongs to Pinfu) in the Go API, with tests that every day of a leap year and a non-leap year maps to exactly one sign and the spans sum to 365.
```

**A2 [MODEL: OPUS] Astronomy module**
```
Implement in Go: Sun ecliptic longitude, Moon ecliptic longitude (abridged Meeus series), and the Ascendant (formula in docs/ASTROLOGY.md), plus arc lookup. Recompute the 38 boundary longitudes from the Sun formula for a non-leap reference year and store them. Test against at least 5 published reference values for each of Moon and Ascendant (cite sources) and edge cases (arc wraparound at 0/360, high latitude). Stateless; log nothing.
```

**A3 [MODEL: SONNET] UI**
```
Build a Yaku Zodiac page: a birth form (date, optional time, city), a result card showing sun, moon, and rising signs with the blurbs (moon uses shadow, rising uses keywords), a 'today's sign' header, a share image, and a clear for-fun disclaimer. Handle unknown time gracefully (show a moon range, skip rising). Responsive, light/dark, accessible, per the root CLAUDE.md.
```

**A4 [MODEL: SONNET] Offline places and time zones**
```
Add an offline city search (bundled GeoNames cities15000 subset) and IANA time-zone resolution so no birth data leaves the app. Add a manual UTC-offset fallback.
```
