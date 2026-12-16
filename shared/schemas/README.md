# Content schemas

JSON Schema (draft 2020-12) for all content under each app's `data/` folder.

| Schema | Validates | Lives in |
|---|---|---|
| `lesson.schema.json` | one lesson (text, tile displays, checks) | `data/lessons/*.json` |
| `glossary-term.schema.json` | one glossary entry | `data/glossary.json` (array) |
| `quiz-question.schema.json` | one multiple-choice question | `data/questions/*.json` (arrays) |
| `scoring-drill.schema.json` | one hand to score (T2/T3) | `data/scoring/` |
| `game-state-drill.schema.json` | one match situation (T5) | `data/scoring/` |
| `common.schema.json` | shared `$defs` (not content) | |

`examples/` has one file per schema. The examples are placeholders: all are `needs_review: true` with an `unverified` source. Don't copy their rules or numbers into real content.

## Required on every item
- `id`: unique kebab-case, never reused.
- `topic`: `learn.1`–`learn.8` or `train.t1`–`train.t6`, with optional dotted subtopic.
- `source`: `{kind, citation, url?}`. Never invent one. If you can't verify, use `kind: "unverified"` and set `needs_review: true`.
- `needs_review`: boolean.

Quiz questions also require `prompt`, `choices` (ids `a`–`f`), `correct` (a choice id), `explanation`, `difficulty`.

## Conventions
- Tiles use compact strings (`123m456p789s1122z`). `0` is a red five, `z` honors are 1–7 (E S W N, white, green, red).
- Answers are computed, not written. In drills, `answer` is optional, and when present it needs `computed_by` (engine or solver, with a version). Leave it out until the engine exists.
- Ruleset options (uma, oka, tie-breaks, kiriage) are configuration. Drills name a `ruleset` id and the values come from `docs/RULES.md`.
- Quiz prompts use riichi terms with no inline definitions. Glossary links go in `glossary_refs` and show only after answering.
- Game-state drills use fixed player seats `p1`–`p4` (`p1` started East), so tie-breaks that depend on initial seating can be applied.

## Checks JSON Schema can't express
The validator (built with the engine, later) must also check that `correct` matches a choice id, that choice ids are unique, that ids are unique across files, that every referenced id (`see_also`, `introduces_terms`, `question_id`, `glossary_refs`, `unlocks_after`) exists, and that the `uma.values`/`table` and `target_placement` fields match the goal kind.
