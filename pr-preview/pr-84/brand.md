# Brand sheet

Primary lockup

charmed

terminal design system

The terminal is the talisman.

Standalone mark

Attachment loop · terminal window · prompt

One color · dark surface

charmed

One color · light surface

charmed

24px

32px

48px

[Download vector mark ↗](https://lanej.io/charmed/assets/charmed-mark.svg)SVG · currentColor · 64 × 72 grid

## [The terminal talisman](https://lanej.io/charmed/brand.html#the-terminal-talisman)

The Charmed mark combines a terminal with a lucky charm. The terminal window becomes the body of a small talisman: an attachment loop above, a faceted outline below, and a shell prompt inside.

| Form                        | Meaning                                               |
|-----------------------------|-------------------------------------------------------|
| Attachment loop             | A charm that can be carried or attached               |
| Faceted frame               | The shape of a talisman, enclosing one compact object |
| Window rail and `>_` prompt | A native terminal interface                           |

The complete silhouette carries the idea in one color. The mark uses the website's accent through `currentColor`; the reversed specimen uses its existing canvas and text tokens. Terminal data keeps its own semantic colors.

## [Use the identity](https://lanej.io/charmed/brand.html#use-the-identity)

The primary lockup pairs the terminal talisman with the lowercase **charmed** wordmark. Use it for documentation, the website, and repository art. The mark can stand alone when the product name is already visible.

| Identity constraint | Requirement                                                                       |
|---------------------|-----------------------------------------------------------------------------------|
| Source              | Use the supplied SVG and retain the loop and faceted outline                      |
| Clearance           | At least one cursor-width of clear space around the mark                          |
| Minimum size        | At least 24 pixels high; use the plain product name where vectors are unavailable |
| Semantic role       | Product identity only; preserve explicit status labels and their own colors       |
| Surface             | Check light and dark legibility; the documentation identity defaults to dark      |

## [Tokens and roles](https://lanej.io/charmed/brand.html#tokens-and-roles)

Charmed uses [**Sage Midnight**](https://lanej.io/sage-midnight/) for its native dark theme and this guide. The talisman takes the sage accent, keyboard focus uses lavender, and selected items use a deeper green surface. The swatches show the values used in the terminal.

Use [`theme.New(theme.Dark)`](https://github.com/lanej/charmed/blob/670e1ce87131e5a88243da16308340aba0273c07/theme/theme.go) for the same palette in a native widget. The guide takes its syntax colors from `Theme.Syntax` and `Theme.Lexical`, tab colors from `Theme.Tabs` and chart colors from `Theme.Series`. Markdown uses independent `Theme.Markup` roles: sage headings, underlined muted blue references, quiet URL destinations, dusty rose strong emphasis, lichen inline code, amber bullets, muted quotes and copper bold table headers. List text keeps its normal prose color; native task and ordered-list markers retain Glamour’s surrounding text style.

## [Typography and code](https://lanej.io/charmed/brand.html#typography-and-code)

Use system sans-serif for documentation and labels. Use bundled JuliaMono for terminal snapshots, source listings, and short inline references. Source examples should use lexical highlighting, while terminal snapshots should retain the ANSI colors emitted by the native fixtures.

Sage code uses regular weight and roman text so color carries the supported distinction. Each accent answers a reading question; a broad lexer category alone does not justify prominence. The shared [Sage source](https://github.com/lanej/dotfiles/tree/master/design-system) owns the roles, and Charmed binds them to native lexer evidence.

| Reading question                                   | Source role and presentation                                                                                                                                              |
|----------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Where is the language structure?                   | Keywords use sage. Ordinary variables, operators, punctuation and generic special tokens stay neutral.                                                                    |
| Where are `return`, `throw` and `raise` sites?     | Native Go, Lua, Python, Ruby and Rust exits and supported TypeScript statement contexts use copper. Ambiguous tokens retain keyword styling.                              |
| Which names are callable or describe types?        | Functions and native annotation names use cyan; proven types and builtin Rust lifetimes use periwinkle.                                                                   |
| Which values are literals?                         | Strings and Ruby symbols use lichen; numbers use cool teal (#52B096), distinct from warning amber, false uses lavender, true uses blue, and null uses neutral gray-green. |
| Where does a string encode or interpolate content? | Native escapes and separate interpolation delimiters use amber; separately classified expressions keep their own roles.                                                   |
| Where does a command expand a variable?            | Shell variable names and `${…}` boundaries use the teal reference role.                                                                                                   |

Native rendering tests can contradict this contract: a decorator, symbol, ordinary keyword, comment or ambiguous lifetime colored amber is a failure, as is a bold Sage keyword or italic Sage comment. Source bytes and caller-supplied Chroma styles must survive. These checks establish the mappings for the exercised lexers; improved reading speed remains a hypothesis requiring comparison on representative code tasks.

Chroma shares Rust `NameAttribute` between named lifetimes and loop-label declarations, so both remain neutral; explicit `'static` and `'_` builtin tokens receive the lifetime color. Rust attribute regions use neutral `Special`, preserving separately tokenized strings. Whole interpolation spans remain strings, including Rust format fields, Python format-like literals and Ruby shorthand references. Only separate native delimiters receive interpolation amber. The guide's Go scanner colors whole string literals without inventing escape spans. Unknown languages remain plain source.

Go, Lua, Python, Ruby and Rust exit roles use native source categories. TypeScript additionally separates statement exits from adjacent property access, property assignments and method signatures using the native token stream; ambiguous bare fields, line breaks and generic methods retain keyword green. JavaScript, embedded HTML and shell keywords remain unrefined because their native categories combine statements with other contexts. Extension and filename selectors use the resolved native lexer identity.

Data syntax distinguishes TOML keys and table headings, YAML string scalars, nulls, references and tags, and escapes inside quoted JSON, TOML, YAML and TypeScript values. Literal TOML and YAML strings retain their raw text. Native Python builtin types and calls receive type and callable roles; unclassified annotation identifiers retain normal text. Caller-supplied Chroma styles keep their native inheritance when they omit a refined role.

## [Composition](https://lanej.io/charmed/brand.html#composition)

Lead with the terminal output. Show alternate states in adjacent variant tabs and a short consumer-API snippet immediately afterward. Display the consumer body without its package or outer function, link required imports and complete source, and include the exact catalog-render command. The same example produces the native output; interactive workbench fixture commands belong in the contributor guide.

## Web palette

**Canvas**`#0d1513`

**Surface**`#17231e`

**Border**`#3c4d44`

**Text**`#d7dfd9`

**Muted**`#a3b1a7`

**Accent**`#acc8b7`

## Typography

Display · system sans / 700**Observe. Compare. Act.**

Body · system sans / 400

Semantic meaning remains legible without color. Keep annotations close to native output.

Code · JuliaMono / 400

```go
theme.New(theme.Dark) // semantic colors
```

## Native semantic colors

The browser identity is intentionally quieter than terminal data. Native colors belong to the Go `theme` package and must not be substituted with web brand accents.

OK Success `#a6cd82`

INFO Information `#8cc5cc`

WARN Warning `#e8c88b`

ERROR Danger `#f18c96`

SERIES Comparison `#a798c9`
