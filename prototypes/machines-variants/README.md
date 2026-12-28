# Prototype: the machine list, and the first run

Throwaway. Never merged. It answers two questions the shipped surface leaves
open, and the answers are the only thing worth keeping.

## The questions

1. When a config has no origin, what should the first-run form look like, and
   where does it live? (audit frame A2, issue #215)
2. At fleet volume, does the machine list still read as cards, or does it need
   a table, and how does the operator get back? (audit frame A3)

## The answers

- **A2.** The form belongs on the Machines screen, not the Home screen, and
  it opens with a choice of origin, because an origin is where a machine
  lives. Picking one writes the fleet config only. The operator still runs
  `stratum plan` and then `stratum apply`, exactly as ADR-021 round 10
  answer E says.
- **A3.** Below ten machines the cards read better, because each card carries
  a sentence and a next step. At ten and above a table wins, because the
  operator compares rows instead of scanning blocks. The table keeps a way
  back to cards.

## Run it

The prototype is one script next to the code it prototypes:
`internal/webui/assets/prototype-variants.js`. It is inert unless the URL
asks for it.

```sh
go build -o /tmp/stratum-proto ./cmd/stratum
mkdir -p /tmp/stratum-proto
```

The scratch config is the smallest one the CLI accepts. Write it to
`/tmp/stratum-proto/config.toml`:

```toml
[kit]
version = 1
default_runtime = "bare"
origin_sources = []
component_sources = []
client_sources = []

[origins.here]
type = "local"
lifecycle = "adopted"
```

Then:

```sh
STRATUM_CONFIG_DIR=/tmp/stratum-proto STRATUM_KIT_DIR=$PWD/config \
  /tmp/stratum-proto web --addr 127.0.0.1:8791
```

`stratum web` prints a URL with a token. Open it, then put the directive in
the fragment. The fragment is the only place it can live: the first load
redirects to `/`, which drops the query string.

```
#proto=<variant>&fleet=<count>&as=<cards|table|auto>&clean=1
```

| Variant    | What it shows                                          |
| ---------- | ------------------------------------------------------ |
| `cards`    | the shipped list, at any fleet size                    |
| `table`    | the list as a table                                    |
| `switch`   | the list with the way back, and the note about why     |
| `firstrun` | the first-run form, with no machine and no origin yet  |

`clean=1` hides the prototype's own switcher, so a capture shows only the
surface. `as` picks which list the `switch` variant shows.

Examples:

```
http://127.0.0.1:8791/?token=<token>#proto=firstrun&fleet=0&clean=1
http://127.0.0.1:8791/?token=<token>#proto=table&fleet=14&clean=1
http://127.0.0.1:8791/?token=<token>#proto=switch&fleet=14&clean=1
```

## The shots

`shots/` holds what the prototype actually rendered, at 1440 wide. They are
the primary source for the doop frames on the canvas
<https://doop.design/c/uSQaoO1sWE>, page "Prototype - machine list variants".

| Shot                                  | What it answers                    |
| ------------------------------------- | ---------------------------------- |
| `shot-6-first-run-no-origin.webp`     | A2: the first-run form             |
| `shot-1-cards-3.webp`                 | the shipped list, small fleet       |
| `shot-2-cards-14.webp`                | A3: the same list, at fleet volume  |
| `shot-3-table-14.webp`                | A3: the table at fleet volume       |
| `shot-4-table-14-with-a-way-back.webp` | the way back from the table         |
| `shot-5-cards-3-with-a-way-back.webp`  | the way back from the cards         |

## What is not in here

- No tests. The prototype exists to answer the two questions above, and a
  test would only slow that down.
- No persistence. The fleet in the prototype is synthetic, in memory.
- No production code. `internal/webui/assets/prototype-variants.js` and its
  one route in `internal/webui/webui.go` are the whole change, and both go
  away when this branch is deleted.
