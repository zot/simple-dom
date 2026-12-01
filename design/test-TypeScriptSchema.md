# Test Design: TypeScript declarations
**Source:** crc-TypeScriptSchema.md

## Test: ark's four inject sites are each found exactly once
**Purpose:** R376, R375 — the request this pass exists for: mini-spec resolves an `Inject:` site to the one declaration of that name
**Input:** copies of ark's `mode-menu.ts`, `link-batch.ts`, `filter-polarity.ts` and `appearance.ts` in `sdom/schema/testdata/ark/`, each parsed with `LangTypeScript`
**Expected:** `rememberBefore`, `createLinkBatcher`, `setGroupPolarity` and `appearanceForColor` each declared exactly once in its file, each by a `function` keyword at bracket depth 0; the pass changes no bytes
**Refs:** crc-TypeScriptSchema.md, crc-BracketLang.md
**Code:** sdom/schema/typescript_test.go
**Alarm:** 1
**Fire alarm:** remove the regex-literal group from `LangJavaScript`. This is the real defect the work began with: `/^rgba?\(` on `appearance.ts` line 11 leaves a paren open to the end of the file. Red: `appearanceForColor` found 0 times, and the other three still once each.
**Inject:** sdom/lang.go:LangJavaScript
@alarm-hash: e07ceadc650931ba
**Pulled:** 2026-12-01 — rang: `appearance.ts: appearanceForColor declared 0 times at top level, want 1`, the other three found once each, as predicted; the ark census also reported `appearance.ts` with a group left open at line 11.

## Test: top-level shapes
**Purpose:** R376, R379, R380 — every keyword, behind every modifier, and the forms that declare nothing
**Input:** one source each: `function a()`, `export function b()`, `export default function c()`, `async function d()`, `export default async function e()`, `function* g()`, `class H {}`, `export class I {}`, `export abstract class J {}`, `export const k = (x) => x`, `let l = 1, m = 2`, `var n`, `interface O {}`, `export type P = 1`, `enum Q {}`, `const enum R {}`, `declare namespace S {}`; and `export default function () {}`, `export default class {}`, `class extends Base {}`, `const [r, g] = x`, `const { y } = x`
**Expected:** each named one declares that name under its keyword — `const enum` as one — and `let l = 1, m = 2` declares `l` alone; the anonymous, heritage-only and destructuring forms declare nothing
**Refs:** crc-TypeScriptSchema.md
**Code:** sdom/schema/typescript_test.go
**Alarm:** 2
**Fire alarm:** drop the modifier group from `tsDeclRe`. Red: every `export`, `default`, `async` and `declare` form declares nothing, while the bare ones still pass.
**Inject:** sdom/schema/typescript.go:tsDeclRe
@alarm-hash: e1e9229c9740a99d
**Pulled:** 2026-12-01 — rang: all four ark sites declared 0 times, and every `export`, `default` and `async` shape in the shapes test declared nothing, while the bare ones still passed.

## Test: a contextual keyword takes its name on its own line
**Purpose:** R377 — `let` ⏎ `x` declares, `type` ⏎ `Foo` does not
**Input:** `let` ⏎ `x = 1`, `function` ⏎ `/* c */ f() {}`, `type` ⏎ `Foo = 1`, `interface` ⏎ `Bar {}`, `namespace` ⏎ `Baz {}`, `const $el = 1`
**Expected:** `let[x]`, `function[f]` and `const[$el]`; the three contextual keywords declare nothing
**Refs:** crc-TypeScriptSchema.md
**Code:** sdom/schema/typescript_test.go
**Alarm:** 3
**Fire alarm:** let `tsNameAfter` cross a newline for every keyword. Red: `type`, `interface` and `namespace` each declare the name on the next line.
**Inject:** sdom/schema/typescript.go:tsNameAfter
@alarm-hash: 837091d1782035a8
**Pulled:** 2026-12-01 — rang: `type[Foo]`, `interface[Bar]` and `namespace[Baz]` each declared across the newline; the other three cases still passed.

## Test: a block ends a statement
**Purpose:** R378 — `function a() {} function b() {}` declares both
**Input:** that source, and `class A {} class B {}`
**Expected:** `function[a] function[b] ` and `class[A] class[B] `
**Refs:** crc-TypeScriptSchema.md
**Code:** sdom/schema/typescript_test.go
**Alarm:** 4
**Fire alarm:** drop `}` from `tsStmtSeps`. Red: `b` and `B` are not found; nothing else in the suite notices, since a newline separates every other pair.
**Inject:** sdom/schema/typescript.go:tsStmtSeps
**Pulled:** 2026-12-01 — rang: `function[a]` and `class[A]` alone, `b` and `B` not found; nothing else in either package objected.

## Test: comments do not hide a declaration and commented-out code is none
**Purpose:** R133, R134, R145 in TypeScript's form
**Input:** `// CRC: crc-X.md | R1` ⏎ `export function f() {}`, `/* c */ function g() {}`, `// function h() {}`, and `/** doc */` ⏎ `export class K {}`
**Expected:** `function[f] function[g] class[K] `
**Refs:** crc-TypeScriptSchema.md, crc-DeclSchema.md
**Code:** sdom/schema/typescript_test.go

## Test: the methods of a top-level class
**Purpose:** R381, R382, R383 — every method shape, each linked to its class
**Input:** a class `Widget extends Base<{ a: 1 }> implements Shape` whose body holds `constructor(x)`, `get size()`, `set size(v)`, `static async *gen()`, `#secret()`, `maybe?()`, `typed<T>(t: T)`, two overload signatures and the implementation of `over`, `abstract draw(): void;`, `get()`, a method under a comment and one after `/* c */` before its paren
**Expected:** each method is a zero-length `DeclarationType` naming it, in order, `over` three times; `ClassOf` on each answers `Widget`, and on the class's own name and on a top-level function's, nil
**Refs:** crc-TypeScriptSchema.md
**Code:** sdom/schema/typescript_test.go
**Alarm:** 5
**Fire alarm:** in `tsBody`, take the first `{` after the class name as its body. Red: the type literal `{ a: 1 }` is taken for the body, and no method is found.
**Inject:** sdom/schema/typescript.go:tsBody
@alarm-hash: 910e00440dd3e843
**Pulled:** 2026-12-01 — rang: the type literal `{ a: 1 }` was taken for the body, and `Widget` declared no methods. The first injection (dropping the condition) left `before` unused and broke the build, so it was rewritten to `if before == before` before it counted.

## Test: what is not a method
**Purpose:** R384 — properties, arrow properties, index signatures, computed and quoted names, static blocks, nested and object-literal classes
**Input:** a class body holding `x = 1`, `handle = () => {}`, `cb: (a: number) => void`, `items: Array<string> = make(3)`, `[key: string]: unknown`, `[Symbol.iterator]() {}`, `"quoted"() {}`, `static { init() }`, and `@dec() decorated() {}`; a function holding a class with a method; an object literal with a method
**Expected:** none of these declares a method — the class itself and the function are the only declarations
**Refs:** crc-TypeScriptSchema.md
**Code:** sdom/schema/typescript_test.go
**Alarm:** 6
**Fire alarm:** in `tsMemberHits`, accept a name without checking that only modifiers precede it on its line. Red: `make` (from `items: Array<string> = make(3)`) and `dec` are reported as methods.
**Inject:** sdom/schema/typescript.go:tsMemberHits
@alarm-hash: e03d0b88b16d222e
**Pulled:** 2026-12-01 — rang: `make` (from `items: Array<string> = make(3)`) and `dec` (from `@dec()`) reported as methods, exactly as predicted.

## Test: JavaScript runs the same pass
**Purpose:** R385
**Input:** `export function f() {}` ⏎ `class C { m() {} }` through `JavaScript` over `LangJavaScript`
**Expected:** `function[f] class[C] [m] `
**Refs:** crc-TypeScriptSchema.md
**Code:** sdom/schema/typescript_test.go

## Test: the pass over ark's TypeScript, against an independent count
**Purpose:** R376, R375, R124 — a census rather than a sample: no unclosed group in any hand-written file, no byte changed, and a top-level count equal to the column-0 keyword count
**Input:** every `.ts` file under `~/work/ark` outside `node_modules`, `dist`, worktrees and the bundled `html` caches; skipped when the checkout is absent
**Expected:** for each file the parse leaves no group unclosed, the pass is additive, and the declarations at bracket depth 0 equal the lines matching `^(export |default |async |declare |abstract )*(function|class|…)\b` with a name after them
**Refs:** crc-TypeScriptSchema.md
**Code:** sdom/schema/typescript_test.go
