# titlecase-go

A zero-dependency Go port of [`python-titlecase`](https://github.com/ppannuto/python-titlecase) (commit `42f43e2`), implementing John Gruber's title-casing algorithm as a standalone CLI filter and Go library function with byte-for-byte behavioral parity.

## Problem Statement

English title casing involves far more than capitalizing every word. Rules such as keeping small words (*a, an, and, of, the, via, vs.*) lowercase unless they appear at the start, end, or after subphrase punctuation, preserving mixed-case identifiers (*iPhone*, `example.com`), handling honorifics (*Mr., Mrs., Ms., Dr.*), `Mc`/`MC` prefixes, `l'`/`d'`/`o'` apostrophe prefixes, hyphenated/slash-separated compounds, and Unicode punctuation/whitespace require a carefully ordered transformation pipeline.

This project ports `python-titlecase` to pure Go standard library—eliminating Python runtime dependencies while preserving exact output parity.

## Architecture

```mermaid
flowchart TD
    A[stdin line] --> B[All-caps detection]
    B --> C[Whitespace-preserving tokenizer]
    C --> D{Per-word rule cascade}
    D --> D1[All-caps initials]
    D --> D2[Prefix apostrophe: d', l', o']
    D --> D3[Mc / MC recursive split]
    D --> D4[Honorifics: Mr, Mrs, Ms, Dr]
    D --> D5[Inline periods & internal caps]
    D --> D6[Small words & slash/hyphen compounds]
    D --> D7[All-consonant acronyms & capFirst]
    D1 & D2 & D3 & D4 & D5 & D6 & D7 --> E[Boundary small-word pass]
    E --> F[Reassemble with original spaces]
    F --> G[Subphrase delimiter pass]
    G --> H[stdout line]
```

## Technology Stack

- **Language:** Go 1.23 (standard library only: `bufio`, `fmt`, `os`, `regexp`, `strings`, `unicode`, `unicode/utf8`)
- **Containerization:** Multi-stage Docker (`golang:1.23-alpine` builder → `alpine:3.20` non-root runtime)
- **CI:** GitHub Actions (`go vet`, `go test`, `go build`)

## Key Features & Engineering Decisions

- **Zero External Dependencies:** Built exclusively with the Go standard library.
- **RE2-Compatible Rule Reconstruction:** Go's `regexp` package uses RE2, which intentionally omits lookarounds and backreferences. Rules that relied on Python `regex` lookarounds/Unicode property classes (such as `UC_ELSEWHERE`, `APOS_SECOND`, `SMALL_FIRST`, `SMALL_LAST`, and `SUBPHRASE`) were rewritten as explicit rune-aware scanners (`matchAposSecond`, `matchUcElsewhere`, `applySmallFirst`, `applySmallLast`, `applySubphrase`).
- **Verbatim Whitespace Preservation:** `splitWhitespace` records exact spacing runs (including tabs and non-breaking spaces) alongside word tokens so intermediate whitespace is preserved untouched.
- **Recursive Compound Handling:** Slash-separated (`up/down`, excluding `//` URLs) and hyphenated (`step-by-step`) tokens recursively invoke `Titlecase(..., false)` on sub-parts.

## Installation & Execution

### Build from Source

```bash
go build -o titlecase .
```

### Run as a CLI Filter

```bash
echo "the lord of the rings: a guide to go" | ./titlecase
# Output: The Lord of the Rings: A Guide to Go
```

### Run with `go run`

```bash
printf "mrs. mcclelland and mcdonald\niPhone and example.com\n" | go run .
```

## Testing Methodology & Verified Results

- **Unit & Reference Suite (`main_test.go`):**
  - `TestTitlecaseCoreRules`: Covers core edge cases (small words, subphrase colons, `Mc`/`MC`, apostrophe prefixes, inline periods, camelCase, hyphen/slash compounds, all-caps normalization, all-consonant acronyms).
  - `TestTitlecaseReferenceDataset`: Validates **2,000** synthetic test cases (`testdata/inputs.txt` → `testdata/expected.txt`) generated against upstream `python-titlecase`.
- **Verified Local Results:**
  - `go vet ./...`: Passed with 0 issues.
  - `go test -v ./...`: All tests passed (`TestTitlecaseCoreRules` + 2,000/2,000 `TestTitlecaseReferenceDataset` cases).
  - `go build ./...`: Clean compilation.

## Docker & Reproducibility

Build and run the containerized binary with a non-root user:

```bash
docker build -t titlecase-go .
echo "the quick brown fox" | docker run --rm -i titlecase-go
```

## Technical Challenges & Lessons Learned

- **RE2 vs. Python `regex`:** Translating lookbehind/lookahead assertions and `\p{Letter}` classes into deterministic Go rune loops avoided regex backtracking while matching Python's boundary semantics.
- **Subphrase & Boundary Interactions:** Ensuring small words after punctuation delimiters (`: `, `; `, `. `, `? `, `! `, `- `, `– `, `— `, `― `) and at line boundaries are capitalized without disturbing surrounding punctuation.

## Upstream Attribution & AI Disclosure

- **Upstream Project:** [`ppannuto/python-titlecase`](https://github.com/ppannuto/python-titlecase) (MIT License), originally based on John Gruber's Perl `titlecase.pl` and Stuart Colville's Python port.
- **AI-Assisted Development Disclosure:** This Go port, test harness, and documentation were developed with AI coding assistance (Antigravity) and verified through automated reference testing.
