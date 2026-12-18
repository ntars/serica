[简体中文](README.md) | [English](README_EN.md)

# Serica

> **Ultimate Goal**: Serica's ultimate goal is to become a **general-purpose Chinese-first programming language** that is **fully self-developed** (from lexing, parsing, type checking and machine-code generation through linking, runtime, standard library, cross-platform UI and every accompanying tool, with no dependence on any external language, compiler, linker or runtime), **complete in specification with zero stubs**, **Chinese-first in every respect** (Chinese lexis, full-width punctuation, Chinese diagnostics, pinyin-derived identifiers, Chinese text processing, a Chinese regex engine, a Chinese proof language and Chinese typesetting), **capable of hosting every software form** (scripts, CLIs, servers, data processing, desktop and mobile UIs, embedded systems, games), **running natively on ten target classes** (three desktop platforms, both mobile platforms, Web, HarmonyOS, WASI/cloud-native, embedded/RTOS/in-vehicle, and game consoles), **backed by production-grade quality** (reproducible builds, fuzzing and differential testing, coverage gates, a performance baseline, SM-series cryptography and supply-chain security, LTS releases and migration) and a **complete ecosystem** (standard library, package manager and central registry, REPL / DAP / LSP / editor plugins / docs site / Playground, community governance and external contributors), and **able to pass a formal specification, conformance certification, textbooks / courses / certification, software-copyright, trademark and Xinchuang standards compliance, and ready for submission** (ministerial mailbox and foundation donation materials).
>
> *(This is a statement of the final target state, not current status; see "Current state" below for progress and done / not-done items.)*

**A Chinese-first general-purpose programming language that is also a multi-source compilation hub: it takes Python / JS / Go / C / Rust / Dart upstream, produces a human-readable Chinese intermediate representation, and emits to LLVM IR, Rust, C and Go (all four targets are now connected and produce executables).**

> **Repository Description**
>
> `行简 Serica：一门全中文的通用编程语言——标识符、关键字与标点均为中文；三层 IR 发射到 LLVM IR、Rust、C 与 Go 四类目标，词表已封版 115 条目，M9 自举三判据全部达标。 | Serica: a Chinese-first general-purpose language — Chinese keywords, three-layer IR emitting to LLVM IR, Rust, C and Go, a frozen 115-entry vocabulary, all three self-hosting criteria met at M9.`
>
> **Topics** (20, English only)
>
> `chinese`, `chinese-programming`, `cjk`, `programming-language`, `compiler`, `language-design`, `cross-platform`, `non-english`, `unicode`, `bootstrap`, `self-hosting`, `general-purpose-language`, `systems-programming`, `native-code`, `wasm`, `arm64`, `concurrency`, `monomorphization`, `automatic-reference-counting`, `bare-metal`

![Status](https://img.shields.io/badge/status-1.0.0%20selfhost-blue?style=flat-square)
[![License](https://img.shields.io/badge/license-MIT-blue?style=flat-square)](./LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)

> **Current state (must read)**: `1.0.0`, **M9** (all three self-hosting criteria 100%). All four targets — LLVM IR, Rust, C and Go — are connected and produce executables; `go run ./seed gate` **passes fully** (build / vet / test / consistency / version / nowords).
>
> | Layer | Status |
> |---|---|
> | ① Lexing | ✅ Implemented |
> | ② Parsing | ✅ Implemented (16 statement forms / 27 section kinds) |
> | ③ Name resolution | ✅ Implemented |
> | ④ Type checking | ✅ Implemented (result reconciliation, boolean/arithmetic interception) |
> | ⑤ Monomorphisation | ✅ Implemented (true generic monomorphisation, R-SER-274 recursive instantiation, all four targets) |
> | ⑥ Lowering to `.sir` | ✅ Implemented (three IR layers exportable) |
> | ⑦ Four emitters | ✅ LLVM IR / Go / C / Rust |
> | ⑧ Target compilation | ✅ `build` invokes downstream toolchains to produce executables |
> | ⑨ Runtime | ✅ ARC, real concurrency on four targets, exception capture (flag + short-circuit return, not zero-cost exception tables) |
> | ⑩ Source-language conversion | ✅ Six front ends — Python / JS / Go / C / Rust / Dart — landed and verified |
>
> **Code size**: `seed/` currently **40,947 lines** of Go (including **37 `func Test`**), plus a 856-line C runtime template in `seed/rt/runtime_c.txt`.
>
> **Measured** (single source `docs/metrics.json`; `bash scripts/acceptance/metrics.sh --check` verifies on every full acceptance run): conformance **222/222** (1 skipped, 0 failed); standard library **57/57**; four targets **228/228** (standard library 57 × 4); end-to-end **244/244** (61 × 4); builtins **140/140** (35 names × 4 targets); examples **40/40**.
>
> **Standard library**: `std/` has 45 pure-Serica modules; **all 35 builtin names in §1.4.1 landed on four targets**; an unregistered name is a compile-time error.
>
> **Explicitly not done (all need human specification or human work)**: full u64 semantics, final pinyin table (314 missing characters), `bare` profile four preconditions, manual `ACCEPTANCE.sha256` seal, full M9 token stream (the word→group map needs manual compilation). **Landed**: generic monomorphisation, real concurrency on four targets, exception capture, six converters, `fmt`/`doc`/`pack`/`lsp`, and the minimal M9 self-hosting loop.

---

## 1. Project Name and Positioning

**What it is**: Serica has three identities on one core.

| Identity | What it is | Who uses it |
|---|---|---|
| **A language** | A fully Chinese general-purpose programming language: keywords, identifiers and punctuation all Chinese | People who want to write programs in Chinese |
| **A hub** | Multiple source languages → Serica AST → multiple target languages | People porting across languages |
| **An OS substrate** | `.sir` as the sole input format for [Taycho-OS](https://github.com/ntars/Taycho-OS) | Taycho-OS |

**One-sentence positioning**: a compiler toolchain that translates multi-language source into a fully Chinese, human-readable IR and then emits to four off-the-shelf backends.

**Version**: `1.0.0` (`VERSION`) ｜ **Maintenance**: active development, single maintainer ｜ **Default branch**: `main`

---

## 2. Introduction

### 2.1 Background

Chinese programming languages have long stopped at "translating keywords": syntax copied from C, punctuation still half-width `{};()`, essentially an English language wearing a coat. One level down — punctuation participating in grammar, diagnostics reporting code-point columns, a type system designed around Chinese expression habits, a toolchain that can self-host — almost no project has done it.

Meanwhile cross-language porting is one-to-one and serial: write a tool for Python to Rust, another for JS to Go. Every language pair starts over, so N source languages × M targets means N×M converters.

### 2.2 Problems addressed

| Problem | Status quo | This project's answer |
|---|---|---|
| Chinese programming stops at "keyword translation" | Syntax is English-language structure; Chinese only replaces symbols | Punctuation **participates in grammar**: `：` opens a section, `。` ends a sentence, `【】` calls, `〈〉` annotates types, `（）` comments. Zero spaces, flush-left, no curly braces |
| Cross-language porting is an N×M matrix | One converter per language pair | **Three-layer IR**: N source-language parsers + M emitters = N+M modules |
| A self-built backend cannot be finished | Self-built x86_64 / arm64 / WASM backends mean tens of thousands of lines of assembly-level code plus three object formats | **Emit to existing backends**: Serica does semantics and types only; instruction selection goes to `llc` / `rustc` / `cc` / `go` |
| IR failures cannot be localised | A single IR layer cannot tell which stage went wrong | **Every layer independently verifiable**: L1 prints back to source for diff, L2 prints to `.serica` for comparison, L3 compiles and runs to compare output |
| Unbounded vocabulary growth | Add a word on every new idea; never converges | **Vocabulary frozen at 115 entries**; new capabilities go through the builtin-name table or the 16 existing statement forms |

### 2.3 Core approach

```text
Serica source / Python / JS / Go / C / Rust / Dart
  │
  ├─① Lex ──────────────────────────→ token stream
  ├─② Parse ────────────────────────→ AST
  ├─③ Names ────────────────────────→ AST with symbols
  ├─④ Types ────────────────────────→ type-annotated AST
  ├─⑤ Monomorphise ─────────────────→ AST without generics
  ├─⑥ Lower ────────────────────────→ .sir (middle-layer IR, text, language-agnostic)
  │
  └─⑦ Emit ──┬─→ Rust AST  → .rs  → rustc
             ├─→ C AST     → .c   → cc
             ├─→ Go AST    → .go  → go build
             └─→ LLVM AST  → .ll  → llc
```

**Exact definition of the three-layer IR**:

| Layer | Name | Form | Consumer | What it verifies |
|---|---|---|---|---|
| **L1** | Source-language AST | Each source language's own tree | Converter | Whether the source structure was understood correctly |
| **L2** | Serica AST / `.sir` | Serica's AST, language-agnostic | Emitters, Taycho-OS | Whether semantics were expressed correctly |
| **L3** | Target-language AST | Rust/C/Go/LLVM trees | Target pretty-printer | Whether the target code structure is correct |

**Key design: `.sir` is the input to layer ⑦, not the output of layer ⑥.** This distinction means "adding a new target language" just needs one emitter and touches none of the earlier six layers.

### 2.4 When to use it

- You want to write system-level or application-level programs in fully Chinese (including punctuation);
- You need to unify multiple source languages into one readable intermediate representation and then emit to multiple targets;
- You study layered compiler verification (every layer independently diffable);
- You need a text IR that an OS can consume directly without linking compiler libraries.

### 2.5 When not to use it

| Not suited for | Reason |
|---|---|
| Wanting to compile and run Serica right now | All four targets compile and run; gate is fully green |
| Wanting a Python semantic compatibility layer | Boundary #2: conversion is **rewriting**, not **compatibility**; "Python list semantics" are not provided |
| Wanting to invoke `cc` / `clang` on `.serica` directly | Red line #3: the self-built backend produces object files directly with zero external compilers (D-0009) |
| Needing a stable version compatibility promise | `1.0.0`, released (tag + GitHub Release) |
| Only wanting Chinese keyword substitution | That is a wrapper; boundary #1 explicitly excludes it |

### 2.6 Strengths

1. **Frozen, checkable vocabulary**: 115 entries / 113 unique word forms / 13 symbol classes / 16 statement forms / 28 semantic hard rules. The numbers are fixed in the specification and verified by `serica gate`.
2. **Every layer independently verifiable**: L1 prints back to source and `diff`s the original; L2 prints to `.serica` for human/AST comparison; L3 (`.smir`) checks semantics before instruction selection and register allocation; L4 disassembly comparison. Four-layer IR with per-layer localisation (D-0009).
3. **124 negative cases in a consistency suite**: negative cases in the specification are not prose but executable test items (`tests/一致性/反例/*.serica`; `cases.json` total 221 is the positive-case table).
4. **`.sir` is text**: human-readable, diff-friendly, no dump tool needed, decouples Taycho-OS from the compiler.
5. **Diagnostics report code-point columns**: `seed/diag` emits both code-point and display columns, so full-width punctuation does not shift reported columns.

### 2.7 Limitations (with impact and workaround)

| Limitation | Scope of impact | Workaround |
|---|---|---|
| **Fixed-length arrays of `字符`/text elements are inconsistent across four targets** | The same `数组〈字符〉〈4〉` prints 0 on LLVM, 20057 on Go, and fails to compile on c/rust (G-06); integer and decimal elements are consistent across four targets | Use integer or decimal elements for now; character-element representation awaits unification across backends |
| **LLVM record storage is on the heap** | Semantics are by-value copy (consistent on four targets, pinned by `记录_值语义` / `记录_跨函数字段`); differs from the literal "stack" in §1.10.1 | Allocation-strategy difference; observable behaviour unaffected; see G-02 |
| **List element types limited to integer classes, decimals, text, boolean and records** | Five element kinds are cross-checked on four targets (`3`, `3.5`, `乙`, `假`, records); pointers/references/arrays/functions/unions and other builtin non-record types still raise `E5007` | `std/字典` is designed with integer keys |
| **`fmt` / `doc` / `pack` / `lsp` are shallow** | All four implemented (`tools: 11/11 OK`), but `lsp` only diagnoses (no completion/goto) and `pack` only archives JSON source (no dependency resolution) | Use `build` / `run` / `check` for the main flow; see §15.1 |
| **Negative case `err-029` suspended** | §1.4.5 does not require comments to end with a full stop; §1.19#29 does; positive case `全词.serica:41,44` contradicts it | Suspended pending a ruling; neither the spec nor the test is changed |
| **1.0.0 released** | Version compatibility promise in `CHANGELOG.md` | `git clone` + `go build`, or take the GitHub Release |
| **M9 self-hosting** | `seed/` (Go) is the historical bootstrapper, archived at `archive/seed/` (D-0009); `compiler/` is all Serica | Serica lexer 99.85% coverage over 71 positive cases, 98.73% self-parse, section sequences 100%, AST tree 74/74 (D-0004/D-0005) |

---

## 3. Core Features

### 3.1 CLI commands

| Command | Status | Trigger → result |
|---|---|---|
| `serica lex <file>` | ✅ | Reads `.serica` → prints token stream |
| `serica check <file>` | ✅ | Lex + parse + names + types → reports errors or passes |
| `serica test <dir> --layer <layer>` | ✅ | Runs layer by layer per `cases.json` → pass/fail/skip counts |
| `serica gate` | ✅ | Six gates (build / vet / test / consistency / version / nowords) → green or non-zero exit |
| `serica version --check` | ✅ | Verifies `VERSION` matches the in-code constant |
| `serica ir <file>` | ✅ | Prints the lowered `.sir` text |
| `serica build <file> --target go` | ✅ | Generates Go source or directly produces an executable |
| `serica build <file> --target llvm-ir` | ✅ | Generates LLVM IR text, then runs `llc` + linker to produce an executable |
| `serica build --target c / rust` | ✅ | Generates source and invokes downstream toolchains to produce an executable |
| `serica run <file>` | ✅ | Compiles and runs; output matches `.expected` |
| `serica fmt <file>` | ✅ | Formatting (§1.2.1), `--check` verify mode |
| `serica doc <file>` | ✅ | Markdown documentation generation (`seed/docgen`) |
| `serica pack` | ✅ | `.spkg` packaging (`--检查` / `--解包`) |
| `serica lsp` | ✅ | stdio JSON-RPC, five-layer diagnostics |

### 3.2 Lexing

- **Two-stage tokenisation**: first match the builtin-name table, then the 115-entry vocabulary; only when neither matches does input go into the identifier buffer.
- **Hard errors**: half-width spaces, leading indentation, and half-width symbols outside the 13 classes (`, : ; ( ) [ ] { } " ' ! ? = + - * / < > & | # @ $ % ^ ~ \``) are all errors.
- **Full-width decimal point**: `3.14` and `3．14` are equivalent; the formatter emits the full-width form.
- **Text escapes**: `「」` is a text literal; to include `」` use `『』`; to include `』` splice with `字符【12303】`.
- **Comments**: `（）`, not evaluated, and `）` may not appear inside.

### 3.3 Parsing

- **27 section labels** (the leading `《篇名》` is a different form from the other 27 bare-word labels).
- **Three section kinds**: ordinary, container (`段结束。` closes), assembly (emitted verbatim, no lexical check).
- **Container nesting ≤ 3 levels**; deeper nesting must be extracted into a function.
- **All 16 statement forms** implemented.
- **Five-level precedence** for expressions.

### 3.4 Consistency suite

```bash
./serica test tests/一致性/ --layer 语法
```

Runs by layer: `词法 → 语法 → 名字 → 类型 → 语义`. **Unopened layers are skipped and counted as skipped; zero executed does not count as pass** — this prevents "untested = passing" false greens.

### 3.5 Gates

```bash
./serica gate
```

Six items: `build` / `vet` / `test` / `consistency` / `version` / `nowords`. `nowords` checks that the code contains no invented words outside the vocabulary.

### 3.6 `.sir` format

Plain-text S-expressions, similar to Lisp / WebAssembly text format.

```text
(module serica-v1
  (version "1.0.0")
  (profile std)

  (type Student
    (record
      (field name Text)
      (field age Int64)))

  (func main
    (params)
    (result Int64)
    (body
      (let tmp Int64 (const 0))
      (return tmp))))
```

**Rules**: ASCII parentheses `(` `)`, `;;` comments, 2-space indentation for readability only, UTF-8, **names in ASCII pinyin** (`甲` → `jia`). `.serica` is for humans in Chinese; `.sir` is for machines in ASCII.

### 3.7 Two profiles

| Profile | Available | Unavailable | Use |
|---|---|---|---|
| `serica-std` | GC, standard library, threads, networking, files | — | Applications and middleware |
| `serica-bare` | `unsafe`, inline assembly, raw pointers, `repr(C)`, `volatile`, no GC | Threads, networking, standard library (except core types) | OS kernels, bare metal |

Same repository, same syntax, same type system; the only difference is which features are available and what the runtime is.

---

## 4. Core Characteristics

### 4.1 Punctuation in the grammar, not just translated keywords

- **Value**: replacing only keywords leaves the language fundamentally English. Punctuation entering the grammar layer is what makes it truly Chinese.
- **Implementation**: 13 symbol classes each with exactly one duty (`seed/lex/token.go`, 262 lines); the lexer hard-errors on half-width symbols and normalises the full-width decimal point (`seed/lex/lexer.go`, 904 lines).
- **Differentiator**: `（）` is taken by comments, so **parentheses are not expression grouping**; compound expressions must be split into statements. The cost is not being able to write `（甲加上乙）乘以丙`; the gain is zero ambiguity and zero symbol bloat.
- **Evidence**: `./serica lex tests/示例/加法.serica` prints the token stream; all 60 negative cases covering half-width symbols and indentation hit.

### 4.2 Three-layer IR, each layer independently verifiable

- **Value**: for problems like "the converted Rust program computes the wrong result", a single-layer IR cannot say whether understanding or emission went wrong.
- **Implementation**: L1 source-language AST / L2 Serica AST (`.sir`) / L3 target-language AST, each printable and readable back (spec §2.2).
- **Differentiator**: most multi-target compilers have one IR layer and can only be debugged end to end. Here every layer can be diffed.
- **Evidence**: `tests/一致性/cases.json` is organised by layer; `--layer` runs a single layer.

### 4.3 Vocabulary frozen at 115 entries

- **Value**: the easiest way for a language design to run out of control is "one more word per idea", never converging.
- **Implementation**: the vocabulary is fixed in spec §1.3: 115 entries (28+15+6+16+6+8+4+3+7+12+10 summed per group); after deduplication **113 unique word forms** (2 homographs at different positions; the manual's 112 was a typo, see R-SER-80 / `docs/manual-gaps.md`). New capabilities go through the builtin-name table (§1.21, open growth without sign-off) or the 16 existing statement forms.
- **Differentiator**: counting conventions are fixed — "vocabulary size" uses 115, "how many words to memorise" uses 113 — so numbers do not drift.
- **Evidence**: the `nowords` item in `./serica gate`; the vocabulary coverage self-check in `spec/SERICA_LANG_SPEC.md` §1.20.

### 4.4 Diagnostics report code-point columns

- **Value**: full-width punctuation occupies two terminal columns; columns computed by display width point at the wrong position.
- **Implementation**: `seed/diag` (343 lines) prints both code-point and display columns.
- **Differentiator**: most compilers give only display columns or only byte offsets.
- **Evidence**: unit tests in `seed/diag/diag_test.go`.

### 4.5 124 negative cases as an executable suite

- **Value**: "this is wrong" in a specification is just prose, and implementers interpret it differently.
- **Implementation**: negative cases are real files under `tests/一致性/反例/`; `cases.json` records `expect` and `layer`.
- **Differentiator**: spec and tests are bound together; changing the spec without the tests turns the suite red.
- **Evidence**: `serica test tests/一致性` → `条目 223（词法 17，语法 137，名字 13，类型 33，语义 21）`, **通过 222 / 运行 222（跳过 1，失败 0）**, plus one suspended case (err-029 spec conflict, left to humans).

### 4.6 Emit to existing backends, keep semantics in-house

- **Value**: three self-built machine-code backends and three object formats are years of team work that never gets finished.
- **Implementation**: Serica itself turns the AST into LLVM IR text and then invokes `llc` for machine code. The difference: **semantics, types and optimisation decisions all live in Serica; LLVM only does instruction selection and register allocation**.
- **Differentiator**: this is not "let gcc compile our language", it is "use an existing backend for instruction selection". Red line #3 (no `cc` on Serica source) remains in force.
- **Evidence**: spec §0.2 lists the difference from the old direction (v2's ten self-built backends) and the rationale.

---

## 5. Design Details and Engineering Trade-offs

### 5.1 Why "no LLVM dependency" was demoted from a red line

- **Situation**: the v2 manual made "no LLVM dependency, no C in between" a red line.
- **Decision**: v3 drops both, replaced by "emit to LLVM IR / target-language source".
- **Reason**: self-built x86_64 / arm64 / WASM backends plus ELF / Mach-O / PE formats are years of work. Keeping the red line would leave the project forever at "lexer only" — which is in fact where v2 stopped.

### 5.2 Why `.sir` is text, not binary

- **Situation**: an IR can be binary (fast) or text (readable).
- **Decision**: plain-text S-expressions.
- **Reason**: readable → inspectable when things go wrong; diff-friendly → version comparison is meaningful; debuggable → no dump tool needed; Taycho-OS reads only this format → the two sides decouple and the OS need not link Serica libraries. **The cost** is slower parsing and generation, acceptable because compilation is not a hot path.

### 5.3 Why `.sir` names are ASCII

- **Situation**: `.serica` uses Chinese identifiers; should `.sir` use Chinese too?
- **Decision**: `.sir` uses pinyin (`甲` → `jia`), decided by Serica's own pinyin table, with no external library dependency.
- **Reason**: `.sir` is read by Taycho-OS and emitters; ASCII is simpler to process and avoids encoding differences across toolchains. `.serica` is written by humans, and Chinese is the point.

### 5.4 Why `（）` cannot double as expression parentheses

- **Situation**: could comments and grouping share round parentheses?
- **Decision**: `（）` is comments only; compound expressions must be split (§1.9.6).
- **Reason**: sharing one symbol for comments and grouping makes "comment or expression?" undecidable at the lexer level. The gains are zero ambiguity and zero symbol bloat; the cost is not being able to write nested parenthesised expressions.

### 5.5 Why comments may not contain `）`

- **Situation**: a comment may mention code containing a right parenthesis.
- **Decision**: not allowed. Two comment sentences instead.
- **Reason**: `（）` is a paired symbol; allowing nesting would require the lexer to track depth. Forbidding it lets the scanner stop at `）` in O(1).

### 5.6 Why only three optimisation passes remain

- **Situation**: v2 had nine optimisation passes (loop optimisation, SSA construction, register-allocation preparation).
- **Decision**: keep only constant folding, dead-code elimination and inlining, done at the `.sir` layer; the rest is left to `rustc -O` / `llc -O2`.
- **Reason**: v2's nine passes were for a self-built backend. With existing compilers as backends, they bring a full optimiser. **Semantic optimisation needs Serica's types and ownership, which only Serica has; instruction-level optimisation needs the target architecture, which only the backend has.** Doing instruction-level optimisation in Serica would mean rewriting LLVM.

### 5.7 Why LLVM IR is the first emitter

- **Situation**: LLVM IR / Rust / C / Go — which emitter first?
- **Decision**: LLVM IR first (M4), Rust second (M5), C third, Go fourth.
- **Reason**: LLVM IR is an intermediate representation whose semantics are closest to `.sir`, so mapping is most direct (no target ownership/GC to consider); one LLVM backend covers x86_64 / arm64 / wasm; the generated `.ll` is text, readable and diffable. Rust is second because its ownership is closest to Serica's borrow annotations. C has the biggest semantic gap (no GC, no coroutines, no Result) and must be simulated. Go's generics use dictionary passing rather than monomorphisation, which must be handled in mapping.

### 5.8 Why "Python list semantics" are not provided

- **Situation**: users coming from Python expect `列表` to behave like Python `list`.
- **Decision**: explicitly not provided (boundary #2).
- **Reason**: a compatibility layer expands scope without bound and is never finished. **Conversion is rewriting, not compatibility.**

### 5.9 Unopened layers count as skipped, never as passing

- **Situation**: when running `test --layer 名字`, the names layer is not implemented yet.
- **Decision**: skipped items count towards "skipped"; **zero executed does not count as passing**.
- **Reason**: otherwise "not implemented" is reported as "all green", the most dangerous false signal.

### 5.10 Suite totals are corrected to measured values, not declarations

- **Situation**: `cases.json` declared `total: 120`, but there were 122 actual items (lex 12 / parse 75 / names 10 / types 16 / semantics 9).
- **Decision**: change `total` to the measured value, note why in `note`, and record it in [ERRORS.md](./ERRORS.md).
- **Reason**: when declaration and measurement disagree, change the declaration and leave a trace. Inflated numbers distort coverage.

### 5.11 Why negative case `err-029` is suspended rather than forced

- **Situation**: spec §1.4.5 does not require comments to end with a full stop, but §1.19 item 29 does; positive case `全词.serica` comments on lines 41 and 44 lack a full stop and must pass.
- **Decision**: mark as suspended; change neither spec nor test.
- **Reason**: the spec is frozen and changing it needs a decision record and human sign-off. Forcing one side makes both untrustworthy. Current output shows "挂起 err-029", counted separately as 1 item, not mixed into failures.

### 5.12 Why the Go seed is kept permanently

- **Situation**: after self-hosting, is the Go seed compiler still useful?
- **Decision**: keep it permanently as the bootstrapper (S-01).
- **Reason**: a self-hosting chain needs a starting point. Deleting the seed leaves no trustworthy bootstrap path when rebuilding from scratch. `THIRD-PARTY.md` notes that the old "delete the seed after self-hosting" wording was corrected by S-01.

---

## 6. Tech Stack and Dependencies

### 6.1 Runtime

| Item | Value |
|---|---|
| Implementation language | Go (seed compiler) |
| Go version | `1.27.4` (`go.mod`) |
| External runtime dependencies | **None** |
| Link dependencies | OS-provided linker (`ld` / `ld64` / `lld`) |

### 6.2 Build-time toolchain

| Tool | Version constraint | Shipped with project | Licence |
|---|---|---|---|
| Go toolchain | ≥1.23 (`go.mod` pins 1.27.4) | No | BSD-3-Clause |
| `llc` (LLVM) | TBD (introduced in M4) | No | Apache-2.0 with LLVM exceptions |
| `rustc` | TBD (introduced in M5) | No | MIT / Apache-2.0 |
| `cc` | TBD (introduced in M5) | No | System-provided |
| `go build` | Same Go toolchain | No | BSD-3-Clause |

**Note**: `llc` / `rustc` / `cc` are **target compilers**, used only at layer ⑧ and never involved in Serica's own semantic analysis. What red line #3 forbids is "feeding `.serica` source to `cc`" — making an external compiler understand Serica — which is different from "using `llc` for instruction selection".

### 6.3 Dependency details

See [THIRD-PARTY.md](./THIRD-PARTY.md). Third-party source dependencies are zero: compiler, runtime, standard library and toolchain are all self-developed. Downstream toolchains (`go` / `cc` / `rustc` / `llc`) are supplied by the user and not distributed with this project.

### 6.4 Licence

**Single MIT**, full text in [LICENSE](./LICENSE). Applies uniformly to all source, specifications, tests and scripts, with no per-directory split and no second licence.

| Content | Path | Licence |
|---|---|---|
| Compiler implementation | `seed/`, `compiler/`, `runtime/`, `std/` | MIT |
| Language specification and docs | `spec/`, `docs/`, `README*.md` | MIT |
| Test cases | `tests/` | MIT |
| Build and tool scripts | `tools/`, `Makefile` | MIT |

Third-party toolchains and name attribution are in [THIRD-PARTY.md](./THIRD-PARTY.md).

---

## 7. Installation and Deployment

### 7.1 Requirements

- Go ≥1.23 (measured with 1.27.4)
- No other dependencies

### 7.2 Install

**Option A: download a prebuilt binary from GitHub Releases (recommended)**

Tags after `1.0.0` (**pure numeric three-part versions such as `1.1.0`, no `v` prefix**) are published automatically by `.github/workflows/release.yml` as three binaries:
`serica-linux-amd64`, `serica-darwin-arm64`, `serica-windows-amd64.exe`.
Download and put it on `PATH`. `1.0.0` itself was released manually without binaries.

> Version rule: the source of truth is `VERSION`; tags match it and are **numeric only** (`1.0.0`, never `v1.0.0`). From `1.1.0` on, tags are always numeric; `release.yml` fails immediately on a `v` prefix.

**Option B: build from source**

```bash
git clone https://github.com/ntars/serica.git
cd Serica
go build -o serica ./seed/
```

**The entry point is the package `seed/`, not the single file `seed/main.go`** — the same package also contains `consistency.go` and `gate.go`; building only one file drops both, and the `test` and `gate` commands go missing.

### 7.3 Verify

```bash
./serica gate
./serica version --check
```

Expected: `VERSION` matches the in-code constant (`1.0.0`); `gate` passes fully.

### 7.4 Upgrade

```bash
git pull
go build -o serica ./seed/
```

See `CHANGELOG.md` for the version compatibility promise; currently `1.0.0` (released).

### 7.5 Uninstall

Delete the directory. `serica` is a single binary with no system-level installation.

### 7.6 Containerisation

No official image. Building requires the Go toolchain:

```dockerfile
FROM golang:1.27 AS build
WORKDIR /src
COPY . .
RUN go build -o /serica ./seed/
FROM scratch
COPY --from=build /serica /serica
ENTRYPOINT ["/serica"]
```

---

## 8. Quick Start

```bash
git clone https://github.com/ntars/serica.git
cd Serica
go build -o serica ./seed/
```

```bash
# 1. Lex
./serica lex tests/示例/加法.serica
# Expected: token stream, one token per line, with type and code-point column

# 2. Lex + parse check
./serica check tests/示例/加法.serica
# Expected: no output (pass); otherwise an E4xxx error code with position

# 3. Run the syntax-layer consistency suite
./serica test tests/一致性/ --layer 语法
# Expected: 通过 222 / 运行 222（跳过 1，失败 0）；语法层 137/137

# 4. Full gate
./serica gate
# Current: ALL PASS (build / vet / test / consistency / version / nowords)
```

**A failing example**:

```bash
./serica check tests/一致性/反例/lex-半角逗号.serica
# Expected: an E4001-class error pointing at the half-width symbol's position
```

**Using the implemented commands**:

```bash
./serica build tests/示例/加法.serica --target go -o /tmp/add.go
# Expected: Go source generated (or an executable produced directly)

./serica build tests/示例/加法.serica --target c
# Expected: invokes cc to produce an executable (two Python-frontend cases in the gate still fail)
```

---

## 9. Configuration

Serica has no configuration files and no environment variables. Behaviour is determined by command-line arguments.

| Argument | Type | Default | Required | Values | Purpose | Example |
|---|---|---|---|---|---|---|
| `<file>` | positional | — | yes (except `gate` / `version`) | file path | input `.serica` source | `tests/示例/加法.serica` |
| `<dir>` | positional | — | required for `test` | directory path | consistency suite directory | `tests/一致性/` |
| `--layer` | option | all layers | no | `词法` / `语法` / `名字` / `类型` / `语义` | run only the specified layer | `--layer 语法` |
| `--check` | option | off | no | none | `version` subcommand: verify consistency | `serica version --check` |
| `VERSION` | file | `1.0.0` | yes | semantic version | version string; `version --check` compares against the in-code constant | — |

**Configuration precedence**: none (no environment variables or config files read). **Hot reload**: not applicable (CLI tool; files are read on each run).

---

## 10. API and Modules

### 10.1 CLI interface

| Command | Arguments | Returns | Error codes |
|---|---|---|---|
| `lex <file>` | file | token stream (stdout) | lexical error → non-zero exit + `E4xxx` |
| `check <file>` | file | empty (success) | lex/parse error → non-zero exit + `E4xxx` |
| `test <dir> --layer <layer>` | directory + layer name | pass/fail/skip counts | any failure → non-zero exit |
| `gate` | none | six-item result | any item failing → non-zero exit |
| `version --check` | none | version consistency result | mismatch → non-zero exit |

### 10.2 Error codes

| Segment | Range | Meaning |
|---|---|---|
| `E1xxx` | specification layer | internal inconsistency in the specification |
| `E2xxx` | gate layer | gate failure |
| `E4xxx` | type layer | type error. Known subcodes: `E4008`–`E4021` (including 7 added in v3.1) |
| `E5xxx` | semantic layer | semantic hard-rule violation. Known: `E5011` |

Full error-code table in spec §1.19 and [ERRORS.md](./ERRORS.md).

### 10.3 Go package layout

| Package | File | Lines | Responsibility |
|---|---|---:|---|
| `seed` (main) | `main.go` | 651 | CLI entry and subcommand dispatch |
| `seed` | `consistency.go` | 300 | consistency-suite runner |
| `seed` | `gate.go` | 117 | six gates |
| `seed/lex` | `lexer.go` | 904 | lexer |
| `seed/lex` | `token.go` | 262 | token type definitions (13 symbol classes) |
| `seed/parse` | `parser.go` | 1659 | parser |
| `seed/parse` | `ast.go` | 578 | AST definitions |
| `seed/diag` | `diag.go` | 97 | diagnostics (code-point + display columns) |
| **Total** | — | **4657** | — |

### 10.4 Rate limits and quotas

**None.** Local CLI tool.

---

## 11. Directory Structure

```text
Serica/
├── seed/                   Go seed compiler (implemented: lexer + parser)
│   ├── main.go             CLI entry and subcommand dispatch (1584 lines)
│   ├── consistency.go      consistency-suite runner (335 lines)
│   ├── gate.go             six gates (117 lines)
│   ├── lex/                lexer (lexer.go 904 / token.go 262)
│   ├── parse/              parser (parser.go 1659 / ast.go 578)
│   └── diag/               diagnostics, code-point + display columns (343 lines)
├── spec/                   language specification and decision records (MIT)
│   └── SERICA_LANG_SPEC.md
├── tests/                  consistency suite (MIT, executable part of the spec)
│   ├── 示例/               example sources from the spec
│   └── 一致性/
│       ├── cases.json      221 positive cases (lex 16 / parse 137 / names 13 / types 33 / semantics 20)
│       ├── 正例/
│       └── 反例/
├── docs/                   design documents
│   └── design/ARCHITECTURE.md
├── tools/                  build and tool scripts
├── src/                    early C scaffolding, **not part of the current build**
├── compiler/ [TO BE BUILT] Serica self-hosted compiler (lexer + parser only at present; four targets full marks)
├── seed/rt/                runtime (GC / exception / coroutine tests)
├── std/                    standard library, 45 modules (pure Serica)
├── VERSION                 `1.0.0`
├── go.mod                  Go 1.27.4
├── Makefile
├── LICENSE                 full MIT text
├── CHANGELOG.md            follows Keep a Changelog
├── CONTRIBUTING.md
├── CODE_OF_CONDUCT.md
├── SECURITY.md
├── ERRORS.md               error and correction log
├── PROGRESS.md
├── TODO.md
└── THIRD-PARTY.md          third-party components and trademark notice
```

| Layer | Responsibility | Does not contain |
|---|---|---|
| `seed/` | runnable Go seed compiler (bootstrapper, kept permanently) | the self-hosted implementation |
| `spec/` | language specification; the single source of truth is the out-of-repo development manual, this is a copy or excerpt | implementation code |
| `tests/` | the executable form of the specification | performance tests |
| `docs/` | architecture decisions and design notes | tutorials |
| `src/` | early C scaffolding, **not part of the build** | any current artefact |
| `runtime/` `std/` `boot/` `compiler/` | planned, not yet created | — |

---

## 12. Performance

### 12.1 Test environment

- Machine: local macOS (Apple Silicon)
- Go: 1.27.4
- Subjects: `tests/示例/加法.serica` (smallest example) and the full `tests/一致性/` suite (221 items)

### 12.2 Method

Go's built-in `testing` and `time` packages; `serica gate` contains timing.

### 12.3 Metrics

| Operation | Scale | Result |
|---|---|---|
| `go build -o serica ./seed/` | 4657 lines | ~1–2 s cold build (no external dependencies) |
| `serica lex` single file | smallest example | < 10 ms |
| `serica test tests/一致性` | 221 items | seconds |
| `serica gate` | six items | seconds |

**Note**: the project is not on a compile-hot path at present (it produces no IR/machine code), so performance is not a bottleneck. The numbers above are order-of-magnitude estimates, not precise benchmarks; re-run `serica gate` on each machine for exact figures.

### 12.4 Bottlenecks

1. **Two-stage tokenisation in the lexer**: each token matches the builtin-name table before the vocabulary, worst case O(builtin table + vocabulary). The builtin table grows openly and is the only thing likely to get slower.
2. **Parsing the text IR**: `.sir` is text, slower to parse than binary. The specification accepts this cost (compilation is not a hot path).
3. **No backend yet**: so there are no code-generation performance figures.

### 12.5 Tuning advice

| Symptom | Adjustment |
|---|---|
| Lexing large files is slow | Check whether the builtin-name table has been accidentally expanded to thousands of entries; it should hold only standard-library function names |
| `gate` gets slow | Check whether the `consistency` item scans unopened layers; unopened layers should be skipped directly |

---

## 13. Security and Privacy

### 13.1 Data collection

**Zero collection.** Local CLI, no network requests, no telemetry, no analytics.

### 13.2 Data storage

No persistence. No configuration files, no caches, no logs written to the user directory.

### 13.3 Transport encryption

None.

### 13.4 Permission model

Reads only the file given on the command line. No network, no writes (other than the binary produced by `go build`).

### 13.5 Known risks

| Risk | Impact | Mitigation |
|---|---|---|
| `serica-bare` profile is not memory-safe | Kernel/bare-metal code can use `unsafe`, raw pointers and inline assembly | Spec §1.10 states: ARC at the article level, manual at the system level. This is a design choice, not a defect |
| Compiling untrusted source | The lexer/parser layers only read, never execute; no code-execution risk | No executable is produced at present, so the attack surface is minimal; reassess once backends land |
| Build depends on the Go toolchain | Supply chain | Standard library and `go vet` only; no third-party packages via `go get` |

### 13.6 Reporting vulnerabilities

See [SECURITY.md](./SECURITY.md). **No absolute security promise** — in particular the `bare` profile explicitly gives up memory-safety guarantees.

---

## 14. Compatibility

### 14.1 Operating systems

| System | Status |
|---|---|
| macOS (Apple Silicon) | ✅ Primary development and verification environment |
| macOS (Intel) | ⚠️ Expected to work, unverified |
| Linux (x86_64 / arm64) | ⚠️ Expected to work, unverified |
| Windows | ⚠️ Expected to work, unverified |

Go cross-compilation supports all platforms; unverified items do not affect `go build`.

### 14.2 Target platforms (emitter output)

| Target | Status |
|---|---|
| LLVM IR → x86_64 / arm64 | ✅ Working (41 of 62 positive cases pass) |
| LLVM IR → wasm | ❌ Unverified |
| C source | ✅ Working (34 of 62 positive cases pass) |
| Rust source | ✅ Working (26 of 62 positive cases pass) |
| Go source | ✅ Working (27 of 62 positive cases pass) |

### 14.3 Go versions

| Version | Status |
|---|---|
| 1.27.4 | ✅ pinned in `go.mod` |
| ≥1.23 | ✅ lower bound declared in THIRD-PARTY.md |
| <1.23 | ❌ unsupported |

### 14.4 Explicitly unsupported

- Half-width symbols (except `0-9` and decimal points inside numbers)
- Half-width spaces and leading indentation
- Curly braces `{}`, square brackets `[]`, parenthesised expression grouping
- Container nesting deeper than 3 levels
- Vocabulary additions or removals (frozen at 115 entries)

---

## 15. Known Issues and Limitations

### 15.1 Known issues

| # | Issue | Scope of impact | Temporary workaround | Tracking |
|---|---|---|---|---|
| 1 | Names layer implemented but without block scope/shadowing | File-level names visible throughout the file; locals must be defined before use | Follow §2.7 constraints | `spec/semantics/S-021.md` |
| 2 | Type layer implemented but data model limited | List elements are `i64` only; generics instantiate only on integers; unsigned/width types are syntax only | See the limitation table in §15.1 | `docs/semantic-gaps.md` |
| 3 | `lsp` only diagnoses; `pack` has no dependency resolution | No completion/goto/package version management | Editor syntax highlighting pending | §5 / `seed/lsp` |
| 4 | Consistency suite `total` once reported 120 | Distorted coverage | Corrected to the measured 122 | [ERRORS.md](./ERRORS.md) |
| 5 | Negative case `err-029` spec conflict | §1.4.5 does not require comments to end with a full stop; §1.19#29 does; positive case `全词.serica:41,44` contradicts it | Suspended for human ruling | [ERRORS.md](./ERRORS.md) |
| 6 | ~~NOTICE still describes the v2 direction~~ | Rewritten as `THIRD-PARTY.md` for v3; old wording forbidding `.c` / `libLLVM` removed | Fixed | §15.3 |
| 7 | `src/` is early C scaffolding | Not part of the build; misleading | Marked "not part of the current build" | §11 |
| 8 | 1.0.0 released | Version compatibility promise in CHANGELOG | `git clone` + `go build`, or take the Release | §7.4 |
| 9 | ~~CI `.c` check contradicts its own statement; currently red~~ | Fixed: the check is narrowed to "`.c` in build outputs"; converter input fixtures and runtime stress fixtures under `tests/` are no longer false positives; `git ls-files` sets `core.quotepath=false` to handle Chinese paths correctly | Local simulation passes; CI jobs `build`/`test` extended to three platforms | `.github/workflows/docs-check.yml` |

### 15.2 Feature status (historical table all landed, verified in round 323)

> The original table marked all 12 items "not started / planned", grossly out of date with reality. **All implemented**:
> name checking (`serica check` reports E300x), type checking (E400x), monomorphisation (R-SER-274),
> AST → `.sir` (`serica ir`), four emitters (`--target llvm-ir|go|c|rust`),
> runtime (ARC + real concurrency on four targets + exception capture), standard library (`std/` 45 modules,
> the 35 builtin names of §1.4.1 landed on four targets), self-hosting (`tests/自举/` minimal loop),
> formatter (`serica fmt`), LSP (`serica lsp`).
> "Three optimisation passes" have no clear specification in the manual and are not implemented.
> Item-by-item evidence in `docs/manual-gaps.md` and the acceptance scripts.

| Feature | Status | Evidence |
|---|---|---|
| Name / type checking | ✅ | `serica check`, E300x / E400x, 124 negative cases |
| Monomorphisation | ✅ | `four-targets: 228/228`, generic first-arg=7 / larger=9 |
| AST → `.sir` | ✅ | `layers: 10/10 OK` |
| Four emitters | ✅ | `examples: 40/40 OK` |
| Runtime | ✅ | ARC + real concurrency on four targets + exception capture |
| Standard library | ✅ | 57 `.serica` cases + `stdexport: 45/45` |
| Self-hosting (minimal loop) | ✅ | `selfhost.sh`, 4 targets × 3 files |
| Formatter / LSP | ✅ | `tools: 11/11 OK` |
| Three optimisation passes | ⛔ No specification in manual | Not invented |

### 15.3 Documentation to sync

- **`THIRD-PARTY.md`**: the "build-time toolchain" and "link-time components" sections are rewritten for v3; the old wording in NOTICE that contradicted four-target emission is removed.
- **`spec/SERICA_LANG_SPEC.md`**: §1.4.5 conflicts with §1.19#29; needs a spec revision (decision record + human sign-off).

### 15.4 The CI `.c` check contradicts its own stated rule

The step in `.github/workflows/` is named "verify no `.c` intermediates", and its comment reads "build outputs must not contain `.c` intermediate files", while the implementation is:

```bash
hits=$(git ls-files '*.c' '*.cc' '*.cpp' '*.h' '*.hpp' | grep -v '^spec/' || true)
```

`git ls-files` lists **all tracked files**, not build outputs. So two hand-written test fixtures were flagged:

| File | Nature | Used by |
|---|---|---|
| `tests/运行时/gc_压力.c` | Hand-written GC stress-test source, 200k allocation rounds | `seed/rt/gc_test.go` reads it, compiles it with `clang` into a temp directory and runs it |
| `tests/运行时/异常_压力.c` | Hand-written exception / Result runtime stress-test source | `seed/rt/exception_test.go`, same pattern |

They are **not build intermediates** — they never enter `dist`, are not generated by the compiler, and are one-off programs written by hand and read by Go tests as fixtures. The repository has a precedent for how the team treats this red line: the real C runtime template is stored as `seed/rt/runtime_c.txt` (856 lines) and loaded with `go:embed`, precisely to avoid the literal appearance of `.c` in the repository. The test fixtures were never renamed to `.txt`, so they were swept up.

**Two possible fixes, pick one**:

1. **Change the criterion** (recommended): replace `git ls-files` with a scan of build output directories (`dist/` / `build/` / `*.o` / `*.obj`), or add `^tests/` to the `grep -v`. Rationale: the rule means "do not use C as the implementation language", not "file names must not end in `.c`", and the test fixtures are exactly using C to verify a non-C runtime.
2. **Rename the fixtures**: rename the two files to `.c.txt` and update the `os.ReadFile` paths in `gc_test.go` / `exception_test.go`. This matches the existing `runtime_c.txt` practice, but every new fixture must remember the rename — a constraint that relies on memory.

**Current status**: CI has been red since `34bb4a1`. The red flag is not a code problem; the criterion is stricter than the rule. It is left unfixed because fixing it involves a semantic trade-off in the criterion that a human should decide; following the repository's convention of "spec conflicts go to a human", it is recorded here rather than changed unilaterally.

---

## 16. Changelog

Follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow [Semantic Versioning](https://semver.org/). Full record in [CHANGELOG.md](./CHANGELOG.md).

**Note**: the versions recorded in `CHANGELOG.md` are **specification versions**, not an indication that executable artefacts exist.

### [Unreleased]

#### Changed
- Architecture direction v3: from "ten self-built backends emitting machine code directly" to "three-layer IR + four-target emission". The red lines "no LLVM dependency" and "no C in between" are dropped; the five red lines "frozen vocabulary", "fully Chinese", "self-developed core", "self-hosting" and "same language at both layers" remain
- Optimisation passes reduced from 9 to 3 (constant folding / dead-code elimination / inlining)
- LLVM IR explicitly the first emitter (M4), Rust / C / Go next (M5)

#### Added
- Parser implemented (`seed/parse`, 2718 lines), syntax layer **75/75**

### [0.0.1] — 2026-11-30

#### Added
- Lexer (`seed/lex`, lexer.go 904 + token.go 262 lines), 13 symbol classes, 115-entry vocabulary, two-stage tokenisation
- Parser (`seed/parse`)
- Consistency-suite runner (`seed/consistency.go`), six gates (`seed/gate.go`)
- Diagnostics module (`seed/diag`), code-point + display columns
- Consistency suite 221 items (lex 16 / parse 137 / names 13 / types 33 / semantics 20)

#### Fixed
- Consistency-suite `total` corrected from the inflated 120: first recorded as 106, then unified to 122 per layered measurement

### [v3.1] — 2026-11-27 (spec version)

#### Added
- Character-literal syntax `字符【「中」】` / `字符【20013】`
- Fixed-length array declaration syntax
- Tagged type-value syntax (`可选` / `成败` / union)
- Builtin-name table chapter (§1.21)
- Two-stage tokenisation
- 3 semantic hard rules (total 25 → 28), 10 negative cases (total 50 → 60), 7 error codes

#### Changed
- Standard-library functions renamed to avoid clashing with vocabulary words (`转整数` → `转换整数` etc.)
- Vocabulary counting convention fixed: 115 entries / 113 unique word forms

---

## 17. Roadmap

**The following is a non-committal plan, with no delivery dates.**

| # | Planned item | Status | Target version |
|---|---|---|---|
| 1 | M2: name checking + type checking | Not started | 0.1.0 |
| 2 | M3: monomorphisation + AST → `.sir` lowering | Not started | 0.2.0 |
| 3 | M3: three optimisation passes (constant folding / DCE / inlining) | Not started | 0.2.0 |
| 4 | M4: LLVM IR emitter (first target) | Not started | 0.3.0 |
| 5 | M5: Rust / C / Go emitters | Not started | 0.4.0 |
| 6 | M5: runtime (`serica-std`) | Not started | 0.4.0 |
| 7 | M5–M6: standard library | Not started | 0.5.0 |
| 8 | `serica-bare` profile eight items (`unsafe` / inline assembly / raw pointers / `repr(C)` / `volatile` / linker script / bare-metal triple / `no_std`) | Not started | 0.6.0 |
| 9 | M6+: self-hosting (rewrite the compiler in Serica) | Not started | 1.0.0 |
| 10 | ~~Sync `NOTICE` to v3~~ | Changed to `THIRD-PARTY.md` and synced to v3 | Done |
| 11 | Resolve §1.4.5 vs §1.19#29 conflict | Pending decision | — |
| 12 | Formatter / LSP / package management | Not started | — |

**Taycho-OS prerequisites** total 8 items (`unsafe` / inline assembly / `no_std` / raw pointers / `repr(C)` / `volatile` / linker script / bare-metal triple), all in the `bare` profile.

---

## 18. Contributing

### 18.1 Development setup

```bash
git clone https://github.com/ntars/serica.git
cd Serica
go build -o serica ./seed/
./serica gate     # baseline must be all green before making changes
```

### 18.2 Branching model

- `main` — stable
- `feat/<topic>` — features
- `fix/<topic>` — fixes
- `./serica gate` must be all green before merging

### 18.3 Commit convention

[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):

```text
feat(parse): implement three-level container nesting check
fix(lex): half-width colon misclassified as full-width
spec: revise §1.4.5 and negative case 29 conflict
```

### 18.4 Pull request requirements

1. All six items of `./serica gate` are green;
2. Changes to lexing or grammar must add corresponding consistency items (positive or negative);
3. **Do not modify §1 language semantics** — it is frozen. Revisions require a new record under `spec/决策/` with sign-off;
4. Do not add or remove vocabulary entries (frozen at 115);
5. Do not introduce third-party Go packages (core self-development red line);
6. Placeholder commands for "not yet implemented" features must be declared in both README and `CHANGELOG.md`.

### 18.5 Code of conduct

See [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md).

### 18.6 Issue templates

| Type | Must include |
|---|---|
| Lexer/grammar error | `.serica` snippet, `serica lex` output, expected vs actual, error code |
| Specification ambiguity | Which two sections, why they conflict, suggested ruling |
| Implementation suggestion | Which layer (①–⑦), whether it conflicts with a red line |

---

## 19. Copyright and Licence

```text
Copyright © 2026 Serica contributors. Licensed under the MIT License.
```

- **Licence**: MIT, full text in [LICENSE](./LICENSE). SPDX: `MIT`. Applies uniformly to all source, specifications, tests and scripts, with no per-directory split.
- **Why MIT**: the specification text needs to be freely excerptable into other implementations, textbooks or exam papers, and the code needs the lowest barrier to adoption. MIT is a single licence for both: redistribution only needs the copyright notice and licence text, commercial use, closed-source use and modification are allowed, and it is **non-copyleft**.
- **Generated artefacts**: programs, IR and object files compiled with the Serica compiler are licensed at the user's discretion; this project claims no rights over them.
- **Third-party attribution**: [THIRD-PARTY.md](./THIRD-PARTY.md)

---

## 20. Third-Party Components and Trademark Notice

### 20.1 Third-party source code dependencies

**None.** The compiler, runtime, standard library and toolchain are all self-developed.

### 20.2 Build-time toolchain

| Tool | Version | Shipped with project | Licence |
|---|---|---|---|
| Go toolchain | ≥1.23 (pinned 1.27.4) | No | BSD-3-Clause |
| `llc` (LLVM, from M4) | TBD | No | Apache-2.0 with LLVM exceptions |
| `rustc` (from M5) | TBD | No | MIT / Apache-2.0 |
| `cc` (from M5) | TBD | No | System-provided |
| `go build` (from M5) | Same as Go | No | BSD-3-Clause |

**Red line #3 remains in force**: never invoke `cc` / `clang` on `.serica` source, never feed Serica source to gcc. What is allowed is using `llc` / `rustc` / `cc` / `go build` to compile **intermediates generated by Serica itself**. The difference: semantics, types and optimisation decisions all live in Serica; external tools only do instruction selection and linking.

### 20.3 Third-party names mentioned in documentation

The specification and this page mention C, C++, Rust, Go, Zig, Python, JavaScript, 易语言, 文言语, 段言, LLVM and WebAssembly to explain design differences. These are for comparison only; the repository contains no source code or derivative works of those projects.

### 20.4 Full statement

See [THIRD-PARTY.md](./THIRD-PARTY.md). That file has been rewritten for v3 and is consistent with this chapter.

**This chapter does not replace the THIRD-PARTY.md file.**

---

## Appendix: Document index

| Document | Content |
|---|---|
| [spec/决策/D-0001.md](spec/决策/D-0001.md) | Architecture decision record D-0001 |
| [CHANGELOG.md](./CHANGELOG.md) | Specification version history |
| [ERRORS.md](./ERRORS.md) | Error and correction log |
| [PROGRESS.md](./PROGRESS.md) | Progress |
| [TODO.md](./TODO.md) | To-do list |
| [CONTRIBUTING.md](./CONTRIBUTING.md) | Contributing |
| [SECURITY.md](./SECURITY.md) | Security policy |
| [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md) | Code of conduct |
| [THIRD-PARTY.md](./THIRD-PARTY.md) | Third-party components and trademark notice |
| [README_EN.md](./README_EN.md) | English version |

---

## Related Files

- Specification version history: [`CHANGELOG.md`](./CHANGELOG.md)
- Error and correction log: [`ERRORS.md`](./ERRORS.md)
- Progress: [`PROGRESS.md`](./PROGRESS.md)
- To-do list: [`TODO.md`](./TODO.md)
- Full licence text: [`LICENSE`](./LICENSE)
- Full licence text: [`LICENSE`](./LICENSE)
- Third-party components and trademarks: [`THIRD-PARTY.md`](./THIRD-PARTY.md)
- Contributing and commit conventions: [`CONTRIBUTING.md`](./CONTRIBUTING.md)
- Vulnerability reporting channel: [`SECURITY.md`](./SECURITY.md)
- Community code of conduct: [`CODE_OF_CONDUCT.md`](./CODE_OF_CONDUCT.md)
- Architecture decision records: [`spec/决策/D-0001.md`](./spec/决策/D-0001.md)
- English version: [`README_EN.md`](./README_EN.md)
