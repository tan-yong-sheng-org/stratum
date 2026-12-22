# UI/UX redesign (proposal)

This folder holds the research, design and evaluation for a redesign of the
Stratum web surface. It is a proposal. Nothing in here has been built yet.

The surface being redesigned is the throwaway prototype in
`prototypes/web-ui/` (branch `prototype/web-ui`, PR 158). The prototype is the
thing being audited; this folder is the proposal for replacing it.

## How to read this folder

| File | Brief section | What it answers | State |
| --- | --- | --- | --- |
| `01-research.md` | 2, 16a | What comparable products do, what real users complain about, what Stratum can borrow | complete |
| `02-product-design.md` | 3, 4, 16b | Who the users are, what the current surface gets wrong, three navigation options, the one we recommend | complete |
| `03-wireframes.md` | 5, 6, 7, 8, 9, 10, 16c | Seventeen screens, drawn, with their states and the flows between them | complete |
| `04-evaluation.md` | 3, 11, 12, 13, 14, 16d | The baseline scorecard, three visual directions, three design iterations, usability scenarios A to F, open risks | complete |
| `05-implementation.md` | 15, 16e | What to change in the frontend, what to change in the API, the roadmap, the one issue to open | complete |
| `research/` | 2 | The 29 raw research files the report is written from. Cited by `file.md:line`, never from memory | complete |

## Rules this folder follows

- Every claim about the current surface cites a file and a line.
- Every score is a simulated evaluation until a person runs the prototype. No
  invented user test results.
- Every screen uses the approved vocabulary in `prototypes/web-ui/README.md`.
  "Apps" is the screen. The brief calls it a marketplace; the concept is a
  marketplace, the label on screen is Apps.
- ASCII only. No em dashes, no arrows, no emoji, no smart quotes.
