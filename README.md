# Riichi Pro Trainer

**Learn riichi mahjong from your first tile, then train for the WRC pro exam.**
Short visual lessons, exam-style drills with worked answers, a quiz that brings missed questions back, and a scoring engine that checks every answer.

| | |
|---|---|
| ![Home page in the peach theme](docs/images/home-peach.png) | ![Home page in the dark pink theme](docs/images/home-dark-pink.png) |
| *Six color themes, including peach (beige with black text) and dark pink, purple, and blue.* | *Every theme is checked against WCAG AA contrast.* |
| ![A lesson with interactive tiles](docs/images/lesson-purple.png) | ![Hand scoring drill](docs/images/train-scoring-blue.png) |
| *Lessons use tap-to-hear tiles and a short check at the end.* | *Hand scoring: find the yaku, han, fu, and exact payment.* |
| ![Cheat sheets page](docs/images/cheat-sheets-light.png) | ![Lesson on a phone](docs/images/phone-lesson-dark.png) |
| *One-page reference sheets, with credit and license.* | *Built mobile-first; works with keyboard and screen readers.* |

## What it does

**Learn** (33 lessons in 8 modules, unlocking in order)
Tiles and suits, sets and pairs, the discard pile, what makes a valid winning hand, riichi and calls, waits and common yaku, han and fu, payments and limit hands, and the match: seats, dealer rotation, honba, renchan, uma, and oka. Every term is defined the first time it appears.

**Train** (for the WRC pro exam)
- **Waits:** pick every tile that completes a hand, from simple waits to full-flush (chinitsu) hands.
- **Hand scoring:** a random winning hand with seat wind, round wind, ron or tsumo, and dora. Enter the yaku, han, fu, and exact payment, then see the step-by-step working.
- **Scoring table:** memorize what each han and fu pays.
- **Game states:** given the scores, round (for example South 4), dealer, honba, riichi sticks, and uma, find the smallest hand that reaches a target placement or limits the uma loss.

**Quiz, review, and progress**
271 questions across Learn and Train. Mark questions for review, get a forced review pass after too many misses, see weak topics, and look things up in a 120-term glossary. Progress is saved in your browser.

**Cheat sheets**
Four printable one-page references (scoring table, yaku, beginner sheet, quick strip) by axellegeyre.com / zessx, used under CC BY-SA 4.0.

## How it works

```mermaid
flowchart LR
  B[Browser] -->|pages| W[Web app<br/>Next.js + TypeScript]
  W -->|/api/*| A[API<br/>Go]
  A --> E[Scoring engine<br/>yaku, fu, han, payments, solver]
  A --> D[(Lessons, questions,<br/>glossary: JSON files)]
  A -.->|optional| S[(Progress store<br/>file, or database later)]
  B -.->|default| L[(Progress in<br/>browser storage)]
```

- Every scored answer is **computed by the Go engine**, not typed in by hand: hand parsing and decomposition, wait detection, yaku, fu, han, payments, and a solver for the game-state drills. It is tested against textbook hands with sources and against thousands of generated hands.
- The rules are **WRC Rules 2025**. Rule choices that the rulebook leaves open are written down and flagged in `docs/RULES.md`.
- Content is JSON in `data/`, validated by the schemas in `shared/schemas/`. Items that are not fully sourced carry `needs_review: true`.

## Run it

Needs Docker with Compose.

```
docker compose up --build
```

Open <http://localhost:3000>. More options (without Docker, tests, free-tier deployment, a database, login) are in `docs/RUN-AND-DEPLOY.md`.

## Documentation

| | |
|---|---|
| `docs/RUN-AND-DEPLOY.md` | Run locally with and without Docker; free-tier deploy, domain, and DNS |
| `docs/PERSISTENCE.md`, `docs/STORAGE.md` | Where progress is kept; connecting a free database; enabling login |
| `docs/SINGLE-SERVICE.md`, `docs/DECISIONS.md` | One service or two; why Go and Next.js |
| `docs/RULES.md`, `docs/EXAM.md` | The rules and exam topics, with citations and open questions |
| `docs/CURRICULUM.md` | The lesson and drill plan |
| `docs/A11Y.md`, `docs/BRANDING.md` | Accessibility checks; logo and color themes |
| `docs/ASSETS.md` | Third-party assets and licenses |
| `REVIEW.md` | What still needs a human: needs_review items, decisions, TODOs |

## Status

All planned steps (R0 to R17) are built and tested: the Go and web test suites pass, the browser checks pass, and the pages have no axe-core violations. Not yet done: penalties (not in the lessons or questions), real-screen-reader testing, a real deployment, and a hosted database or login (designed, stubbed, not switched on). Details in `REVIEW.md`.

## Credits and licenses

- Cheat sheets: axellegeyre.com / zessx, **CC BY-SA 4.0**, from <https://zes.sx/riichi>, shown unmodified. See `docs/ASSETS.md`.
- Rules text is paraphrased from WRC Rules 2025 (CC BY-NC-SA 4.0), with citations. That license's NonCommercial and ShareAlike terms matter for how this project can be licensed or sold: see `docs/RULES.md` section 0.
- Fonts: Nunito and Noto Sans JP outlines, SIL Open Font License 1.1.
- Tile artwork, palette, and placeholder logo: original.
- **This repository does not yet have a license for its own code.** Choose one before publishing (see the note on the WRC license above).
