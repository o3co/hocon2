# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/).

## [Unreleased]

### Fixed

- The version stamped in the released binaries (`go version -m hocon2json`) no
  longer ends in `+dirty`.

## [0.10.0] - 2027-01-02

### Changed — go.hocon 1.15.0: substitutions and merges read as in Lightbend 1.4.10

The parser and adapters move from v1.14.0 to v1.15.0. Most configs convert the
same; some that converted before are now an error, and a few give another
value. "Before" means hocon2 0.9.0.

**BREAKING: output that changes without an error.** Look for these first, or
convert your files with both versions and compare. They apply to all four
forward converters.

| In a config | 0.9.0 | Now | To keep the old output |
| --- | --- | --- | --- |
| `a = -.5` | the number `-0.5` | the string `"-.5"` | `a = -0.5` |
| `b = ${x}`, then `b.c = 1` (with `x = { k = 1 }`) | `{ "c": 1 }`: `k` was lost | `{ "c": 1, "k": 1 }` | Remove `b = ${x}` |
| `a = { x = 1 }`, `a = ${?UNSET}`, `a = { y = 2 }` | `{ "y": 2 }` | `{ "x": 1, "y": 2 }` | `a = null` before the last line |
| `a = 1`, `a = ${?UNSET1}`, `a = ${?UNSET2}` | `a` is missing | `1` | Remove `a = 1` |
| `c = ${d}`, then `c.x += 1` and `c.x += 2` on two lines (with `d { x = [] }`) | `[1, 2]` | `[2]`: the first append is lost | `c { x += 1, x += 2 }` |
| `a = [init]`, `a = [${?a}, x]` | `[["init"], "x"]` | `["x"]` | `a0 = [init]`, `a = [${a0}, x]`; to extend the list, `a = ${?a} [x]` |
| `${?a . b}` | finds what `a.b = 1` sets | finds what `a . b = 1` sets, or nothing | `${?a.b}` |
| Two files: `a { helper = 0 }` in the first; `a = null`, then `a = { x = 1 }` in the second | `{ "helper": 0, "x": 1 }` | `{ "x": 1 }`: the `null` hides the first file's `a` | Remove `a = null` |

**BREAKING: input that no longer converts:**

| In a config | Write instead |
| --- | --- |
| A tab or another control character inside `"…"`, in HOCON and in `json2hocon` input | An escape, `"a\tb"` |
| `a = -.5e+3` | `a = -0.5e+3` |
| `b = ${a}`, where `a = ${?UNSET}` has no value | `b = ${?a}`, or a default for `a` |
| `b = ${x}`, then `b.c = 1`, where `x` has no value | `b = ${?x}` |
| `a = ${?UNSET} ${x}`, where `x` is a list or an object | No space: `a = ${?UNSET}${x}` |
| `o = { old = ${o}, v = 2 }` or `a = [${a}, x]`: a required reference to the key it is written in | Give the earlier value its own key: `o0 { v = 1 }`, `o = { old = ${o0}, v = 2 }` |
| `a = ${b.k}` on a line before `b = 5` and `b = { k = ${c} }` | Move `a` below `b`, or remove `b = 5` |
| `a = [1] text`, when a later line sets `a` again (it was already an error otherwise) | Remove the line |
| `+=` inside a list: `l = [{ k += 1 }]` | `l = [{ k = [1] }]` |
| `include "x.conf" b = 2` on one line | A newline or a comma before `b` |
| `${x//y}`, `${?x//y}` | `${"x//y"}`, `${?"x//y"}` |
| `${a . b}` | `${a.b}` |
| More than 5,000 levels of nesting, in HOCON, JSON, YAML or TOML input ([go.hocon#233](https://github.com/o3co/go.hocon/issues/233)) | Fewer levels |

**What works now:**

- `json2hocon` reads an emoji written as an escaped pair
  (`"\uD83D\uDE00"`), as most JSON writers produce it; it was a parse error.
  The same escape works in HOCON input.
- A substitution cycle written twice no longer crashes the converter
  ([go.hocon#218](https://github.com/o3co/go.hocon/issues/218)):
  `a = ${?b}` / `b = ${?a}` twice converts to `{}`. A large web of such cycles
  stops with `resolution limit exceeded`.
- `r = ${x.u}` finds a key of `x = { u = 2 } { v = 3 }`; it was an
  `unresolved substitution` error.
- An error inside an included file names that file.

**Reverse converters** (`json2hocon` and siblings) write a control character as
an escape (`\u0001`), where they wrote it raw: go.hocon 1.15 and Lightbend
reject a raw one inside `"…"`. Other strings are written as before.

**Speed:** converting takes longer, up to about 1.6 times as long in our
measurement: 97 ms instead of 59 ms for a 1 MB file with 24,000 substitutions.

Rarer cases, and the reasons, are in the go.hocon release notes for
[v1.15.0](https://github.com/o3co/go.hocon/releases/tag/v1.15.0) and, for the
1.14 patches this also brings in,
[v1.14.4](https://github.com/o3co/go.hocon/releases/tag/v1.14.4) and
[v1.14.5](https://github.com/o3co/go.hocon/releases/tag/v1.14.5).

## [0.9.0] - 2026-10-16

### Changed — go.hocon 1.14.0: Lightbend number reading

The parser and adapters move from v1.13.0 to v1.14.0. What reaches hocon2's
forward converters (`hocon2json`, `hocon2yaml`, `hocon2toml`,
`hocon2properties` alike):

- **BREAKING: a token that starts like a number is read the way Lightbend
  reads it.**
  - Values that were strings become numbers: `a = 1.`, `-1.`, `1.e5`, `-.5`
    now convert to `1`, `-1`, `100000`, `-0.5` (were `"1."` etc.). They are
    floats, so TOML writes them as `1.0`, `-1.0`, `100000.0`, `-0.5`.
    `1.e+5` and `-.5e+3`, which were errors, convert to numbers too.
  - These are now parse errors: a run that is not a number and contains `+`
    (`a = 1e+5.5`, `a = x 1e+5.5`), and a numeric key written directly before
    `+=` (`1+= 2`). The message reads `reserved character '+' outside quotes`.
  - A number that now reads as one but overflows float64 is an error:
    `a = 1.e999` (was the string `"1.e999"`) fails with `invalid float`.
  - **Workaround**: quote the value to keep a string (`a = "1."`,
    `a = "1e+5.5"`); write a space before `+=` (`1 += 2`).
- **A concatenation element that fails to parse is now an error instead of
  being dropped**: `a = prefix 1e999` converted to `"a": "prefix"`, silently
  losing data; it now fails with `invalid float` (an out-of-range integer
  there fails with `invalid int`).
- In a key that starts with a number, whitespace after a trailing dot is kept,
  as on every other key path: `123foo. bar = 1` converts to
  `{"123foo": {" bar": 1}}` (was `"bar"`).
- The reverse converters (`json2hocon` and siblings) are unchanged for valid
  JSON / YAML / TOML / Properties input: strings such as `"1."` or `"-.5"` are
  emitted quoted and round-trip exactly. `json2hocon` reads its input with the
  HOCON parser, so non-strict JSON follows the new number reading
  (`{"a": 1.}` now emits the number `a = 1.`).
- Not visible in hocon2: the exact duration / byte-size arithmetic, the
  duration overflow error, exponent forms in unit values and `ByteSize` /
  `Period` apply to go.hocon's typed getters, which hocon2 does not use — unit
  values still convert as the text written.

Full detail in the
[go.hocon 1.14.0 release notes](https://github.com/o3co/go.hocon/releases/tag/v1.14.0).

## [0.8.0] - 2026-08-26

### Changed — go.hocon 1.13.0: the four-implementation spec-correction release

The parser and adapters move from v1.12.0 to v1.13.0, the lockstep release that
aligns all four sibling implementations with Lightbend on a group of spec
corrections. What reaches hocon2:

- **Triple-quoted strings preserve CR/CRLF verbatim** (previously normalized to
  LF). A conversion whose HOCON input carries `\r\n` inside `"""…"""` now
  reproduces it in the output — BREAKING if a downstream consumer relied on the
  old normalization.
- **Self-reference and delayed-merge corrections (S9.2 / S13.12 / S13a.12)** —
  edge cases around `a = ${a}` chains and object-over-array overrides now
  resolve the way Lightbend does, so some inputs produce different
  (now-correct) trees, and some previously-accepted cycles are now errors.
- The `*2hocon` reverse converters now quote a bare `include` key
  (`"include" = …`) in their output, which Lightbend would otherwise reject on
  re-parse.

Full detail in the
[go.hocon 1.13.0 release notes](https://github.com/o3co/go.hocon/releases/tag/v1.13.0).

### Changed — go.hocon 1.12.0, which changes what `.env` input is accepted

The parser and adapters move from v1.11.0 to v1.12.0. Most of that release is
adapter hardening that reaches hocon2 without any behaviour a user would notice
— a silent U+FFFD substitution stopped, a depth limit added, a YAML stream whose
first document was empty no longer discarding the file.

One change is **BREAKING in both directions** and does reach `env2hocon`:

- the prefix filter now runs **before** validation, so a `.env` that used to be
  rejected may now load
- a variable name containing whitespace or `#` is now **refused**, so a `.env`
  that used to load may now fail — quote or fix the name

Whitespace there is the Unicode `White_Space` property, pinned across the four
implementations rather than inherited from each language's stdlib
([xx.hocon#78](https://github.com/o3co/xx.hocon/issues/78)). Full detail in the
[go.hocon 1.12.0 release notes](https://github.com/o3co/go.hocon/releases/tag/v1.12.0).

## [0.7.0] - 2026-07-26

### Added — reverse conversion (foreign format → HOCON)

- **Four new commands read a JSON / YAML / TOML / Properties file and render
  HOCON**: `json2hocon`, `yaml2hocon`, `toml2hocon`, `properties2hocon`. This
  completes the bidirectional promise (`hocon2X` was one-way); an existing config
  in another format can now be imported into HOCON.
- Input parsing reuses the [go.hocon adapters](https://github.com/o3co/go.hocon/tree/develop/adapters)
  so the format-mapping rules (TOML dates → strings, YAML 1.2 core schema, BOM
  stripping) are shared with the parser libraries rather than a second copy that
  could drift. Output uses the new `Config.RenderHOCON()` emitter
  (go.hocon v1.11.0).
- The conversion preserves types across the round trip: a Properties value or a
  JSON string `"8080"` is quoted so it re-parses as a string, not a number. A
  `${...}` in an input value is emitted **literally** — foreign data is data, not
  a substitution to resolve.
- The reverse commands mirror the forward ones: `-o` / `-overwrite` / `-validate`,
  stdin or one FILE, and the same atomic output write. There is no `-env-file`
  (nothing to resolve). Reverse takes a single input, not a merge set.
- Note: YAML scalar resolution is the YAML library's answer, not a guarantee here
  — whether a bare `010` is `8` or `10` depends on the parser. Quote values that
  must survive verbatim.

### Changed

- Bump `go.hocon` from v1.10.0 to **v1.11.0** (adds the `RenderHOCON()` emitter
  and adapter fixes) and add `go.hocon/adapters` **v1.11.0** as a direct
  dependency (the reverse decoders reuse it for input parsing).

## [0.6.0] - 2026-07-25

### Changed

- Bump `go.hocon` parser from v1.1.0 to **v1.10.0** — brings Lightbend-parity
  fixes for include-scope substitution resolution, `+=` accumulation across
  includes, self-referential append chains, key-path whitespace/trailing-dot
  handling, and improved `Unmarshal` (null preservation in `map[string]any`,
  numeric-keyed objects to slices). v1.9.0–v1.10.0 add the S3.1/S3.5/S19.8/S11.7/S8.1
  spec corrections and the full `java.util.Properties` include syntax (S23.5/S23.6).
  The v1.10.0 `adapters/` module is a separate Go module and is not pulled in.

### Fixed

- `-validate` now stops after parsing, making it a pure syntax check as documented (#16)
- Failed encodes no longer corrupt the output file — output is written to a temp file and renamed into place atomically (#15)
- `-env-file` now accepts `export KEY=value` lines as written by direnv/dotenv (#14)

## [0.5.0] - 2026-04-07

### Changed

- Bump `go.hocon` parser from v0.3.0 to v1.1.0 — brings scalar raw-string representation, improved substitution handling, and full Lightbend conformance

## [0.3.0] - 2026-03-20

### Added

- `-compact` and `-indent` options for JSON output formatting
- `-o` output file option with `-overwrite` safety flag
- Windows binary releases
- This CHANGELOG

## [0.2.0] - 2026-03-20

### Changed

- Module path changed from `go.hocon2` to `hocon2`

### Added

- Japanese README

## [0.1.0] - 2026-03-20

### Added

- HOCON to JSON, YAML, TOML, and Properties conversion
- Multi-file merge with right-precedence
- Stdin and file input support
- Lightbend conformance tests (equiv01–equiv05)
- GoReleaser configuration for Linux and macOS
