# UI/UX redesign (research archive)

This folder holds the research, design and evaluation for a redesign of the
Stratum web surface. It was written on 2026-12-23 against the throwaway
prototype in `prototypes/web-ui/` (branch `prototype/web-ui`, PR 158).

**It is an archive, not a live proposal.** The prototype it audited was closed
unmerged on 2026-12-27, and the surface that ships is PR 182 (branch
`feat/web-ui`). Two things here no longer describe what ships:

- the read-only rule the wireframes are built on was retired on 2026-12-25 by
  ADR-021 (`docs/adr/ADR-021-web-surface-and-operator-sessions.md`), which
  lands with PR 182.
- the baseline scorecard in `04-evaluation.md` section 2.1 (50 out of 100) was
  taken against the prototype, not against the shipped surface. The same six
  criteria and the same weights, re-scored against the shipping code, give
  77 out of 100. That re-score is a judgement, not a measurement, and it is
  recorded on the audit page of the design canvas, not in this folder.

What stays is the corpus: the 29 research files, the vocabulary they
established, and the citations in them. Every later claim about this surface
is checked against that corpus. What stops is the false baseline - 50 out of
100 must not be cited as the current score of the Stratum web surface.

The audit page of the design canvas is
[doop.design/c/uSQaoO1sWE](https://doop.design/c/uSQaoO1sWE).

## How to read this folder

| File | Brief section | What it answers | State when written |
| --- | --- | --- | --- |
| `01-research.md` | 2, 16a | What comparable products do, what real users complain about, what Stratum can borrow | complete |
| `02-product-design.md` | 3, 4, 16b | Who the users are, what the current surface gets wrong, three navigation options, the one we recommend | complete |
| `03-wireframes.md` | 5, 6, 7, 8, 9, 10, 16c | Seventeen screens, drawn, with their states and the flows between them | complete |
| `04-evaluation.md` | 3, 11, 12, 13, 14, 16d | The baseline scorecard, three visual directions, three design iterations, usability scenarios A to F, open risks | complete |
| `05-implementation.md` | 15, 16e | What to change in the frontend, what to change in the API, the roadmap, the one issue to open | complete |
| `research/` | 2 | The 29 raw research files the report is written from. Cited by `file.md:line`, never from memory | complete |

The state column is the state of the work on 2026-12-23, when the folder was
written against the prototype. It is not a claim that any of it is waiting to
be built.

## Rules this folder follows

- Every claim about the current surface cites a file and a line.
- Every score is a simulated evaluation until a person runs the prototype. No
  invented user test results.
- Every screen uses the approved vocabulary in `prototypes/web-ui/README.md`.
  "Apps" is the screen. The brief calls it a marketplace; the concept is a
  marketplace, the label on screen is Apps.
- ASCII only. No em dashes, no arrows, no emoji, no smart quotes.
