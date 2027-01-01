Developer workflow

# Build native terminal interfaces.

Use Charmed's components, explore their real terminal behavior, and publish a verified guide without a separate browser application.

[**Use components**Theme and compose native Go widgets](https://lanej.io/charmed/development.html#use-charmed) [**Extend the library**Implement and document new capabilities](https://lanej.io/charmed/development.html#add-a-component) [**Publish the guide**Review a PR preview before merge](https://lanej.io/charmed/development.html#publish-documentation)

## [Use Charmed](https://lanej.io/charmed/development.html#use-charmed)

Start with [Getting started](https://lanej.io/charmed/getting-started.html) to install Charmed and run an editable field. This contributor guide covers adding capabilities, checking their documentation and publishing the verified site. The [documentation standard](https://lanej.io/charmed/documentation-standard.html) defines the content and rendered bounds used throughout the guide.

| Work                         | Entry point                                                                       |
|------------------------------|-----------------------------------------------------------------------------------|
| Use a public component       | [Component catalog](https://lanej.io/charmed/atoms.html) and its consumer example |
| Coordinate a complete screen | [Recipes](https://lanej.io/charmed/recipes.html) and the composition guide        |
| Change library behavior      | Native Go packages, registry stories and retained-behavior tests                  |
| Change the guide             | Markdown, consumer examples and the shared site template                          |

The bundled dark preset and Markdown specimen are checked in. `scripts/sync_sage_tokens.py` is an optional importer for a pinned [Headland release](https://github.com/lanej/headland/releases). To refresh the default, update the tag and input digests before running the importer. Pass `--check --headland /path/to/headland` to compare against a local checkout of the pin. Charmed's normal checks and builds use the checked-in data.

For a custom palette, pass `--palette ./palette.json` to Workbench `run` or `capture` with the dark theme. JSON accepts the `roles` and `palette` objects from a shared color export, plus optional `series` and `sequential` arrays. For example, `{"roles":{"accent":"#92C1E5","syntax.keyword":"#DFC37A"}}` supplies two overrides. Omitted entries inherit the bundled preset. Workbench reports malformed colors before rendering.

## [Inspect a native fixture](https://lanej.io/charmed/development.html#inspect-a-native-fixture)

The workbench uses Charmed's [CLI help formatter](https://lanej.io/charmed/molecules-commands.html#cli/help). Compare `go run ./cmd/workbench --help` with `go run ./cmd/workbench help capture` to see the root's commands and a subcommand's flags.

The documentation snapshots are deterministic captures of real Go components, not browser recreations. Use the terminal runner when you need to inspect keyboard behavior, animation, focus, or resizing.

```sh
go run ./cmd/workbench list
go run ./cmd/workbench run screen/services
```

Run from the repository root with **Go 1.26.12+**. Use Ctrl+C to exit. You can pass fixture-specific options such as `--theme light`, `--legend`, or `--columns 40`; see the [component registry](https://github.com/lanej/charmed/blob/ddae84672daede8b5eaa23bc7db681258edc6f5f/story/catalog.go) for available fixtures.

## [Capture syntax conformance](https://lanej.io/charmed/development.html#capture-syntax-conformance)

Build the workbench from a committed checkout to bind native rendering to its source revision. `syntax-capture` reads UTF-8 source and emits JSON containing ANSI rows, input and bundled Sage token SHA-256 hashes, Chroma version, and the build's Git revision and dirty flag. The command takes no external theme or expected colors.

```sh
go build -buildvcs=true -o /tmp/charmed-workbench ./cmd/workbench
/tmp/charmed-workbench syntax-capture --source example.toml \
  --language toml --surface syntax --width 112
/tmp/charmed-workbench syntax-capture --source example.toml \
  --language toml --surface codeblock --width 112
```

The `syntax` surface calls `text.Syntax`; `codeblock` calls `text.CodeBlock` and the Markdown renderer, including its raised background and padding. JSON source rendering identifies Charmed's scanner separately from Chroma. Unknown languages, invalid UTF-8, missing build provenance and rows wider than the requested width fail with an error. Commit changes and rebuild before comparing captures against a clean checkout; dirty captures are useful during development but cannot identify later edits to the same working tree.

## [Add a component](https://lanej.io/charmed/development.html#add-a-component)

Organize Go packages by capability. Atomic categories describe composition depth rather than package layers. Implement a wrapper where useful defaults, semantics or reusable composition justify one, then document the native API and any lifecycle operation that reapplies customization.

| Required piece        | Purpose                                                                                                              |
|-----------------------|----------------------------------------------------------------------------------------------------------------------|
| Native implementation | Preserve deliberate upstream capabilities described in ARCHITECTURE.md                                               |
| Registry story        | Set Level, Family and actual Composes dependencies; duplicate IDs, cycles and upward-level dependencies are rejected |
| Consumer example      | Add docs/snippets/story\_id.go with explicit sample data, construction and rendering through public APIs             |
| Renderer registration | Add the example to docs/snippets/render.go; the displayed body produces the default Example frame                    |
| Integration guidance  | Document data updates, focus, sizing and customization in docs/component-guidance.json                               |
| Page profile          | Classify new Markdown in docs/standards.json and use the shared template                                             |

Keep fixtures independent of production services and application decisions. Consumer examples are compiled and linted with the library. Missing examples fail generation, and the output must be visually useful after initialization. Fixture variants explore states beyond the minimal example; implementation source stays separately linked.

## [Verify changes](https://lanej.io/charmed/development.html#verify-changes)

Install just and ShellCheck, then use the checked-in targets for local work. The fast source gate checks complete documentation sources without compiling Go; the optional staged-tree hook runs that same gate before a commit, and CI enforces it independently.

```sh
just hooks
just docs-check
just lint
just ratchet
just check
just docs
```

| Gate          | What it establishes                                                                                                   |
|---------------|-----------------------------------------------------------------------------------------------------------------------|
| docs-check    | Paragraph and run budgets, example length, required task sections and declared profiles                               |
| lint          | Formatting, vet, module tidiness, strict Go lint and ShellCheck                                                       |
| ratchet       | Remove resolved findings; never grow the existing baseline                                                            |
| check         | Full lint, uncached race tests and reachable-vulnerability checks                                                     |
| docs          | Source checks, native generation, component structure and local file/anchor validation                                |
| Responsive CI | Browser overflow, content measure, artifact placement, visible examples, touch, keyboard and no-JavaScript navigation |

The full Go quality gate runs on Linux and macOS. Bounds and diagnostics support review, rather than proving the example is understandable. Inspect the chart, input and inspector together at desktop and mobile sizes, then retain representative screenshots when changing the shared template.

## [Measure rendering](https://lanej.io/charmed/development.html#measure-rendering)

Measure repeated views separately from startup and idle behavior. The retained benchmarks construct models before timing, exercise native output and report allocations. Run comparisons sequentially on the same machine, toolchain, terminal color profile and allocation; concurrent builds and tests distort timing. Include `./layout`, `./gitui` and `./collection` to measure clipping, ignored keys and visible grid windows.

```sh
go test -c -o /tmp/charmed-render.test ./story
env -u NO_COLOR TERM=xterm-256color COLORTERM=truecolor /tmp/charmed-render.test \
  -test.run '^$' -test.bench '^BenchmarkRender$' \
  -test.benchmem -test.benchtime=200ms -test.count=3
```

Native runtime updates remain event driven. Screens reuse one cleared canvas at their current allocation, and only fixed workbench fixtures retain their source rendering. Interactive views present current model state using component-owned caches and explicit invalidation. Resizing replaces retained buffers rather than accumulating allocations for previous sizes; folded inspector bodies and unchanged Git searches avoid rebuilding content.

## [Reuse prepared content](https://lanej.io/charmed/development.html#reuse-prepared-content)

Use `layout.Compile` for a stable declaration and `Screen.ArrangeCompiled` for successive allocations. Compilation copies caller-owned nodes and validates their branches; resolving each new size still checks geometry and design rules. Recompile after changing the declaration. The existing `Arrange` remains suitable for mutable declarations.

`Screen.RenderRetained` accepts a map of region IDs to `tui.RegionView{Revision, Render}`. Each callback receives its allocated size. Advance the region revision after changing anything visible, including native styles, scroll, focus, data, theme or symbols. Zero is a valid revision; replacing a callback alone does not invalidate its result. Same-size moves reuse content, hidden regions release output, and switching to immediate `Render` clears retained state. Calls remain serialized by the owning model.

| Work                   | API and responsibility                                                                                                                                   |
|------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------|
| Markdown preparation   | `text.PrepareMarkdown(source, palette, options...)` owns source and presentation; `document.Render(width)` reflows without parsing or highlighting again |
| Git list geometry      | `ResizeViewport(size)` follows selection and updates visibility; `Resize(size)` also reapplies presentation                                              |
| JSON viewport geometry | `ResizeViewport(width, height)` avoids reprojection on height changes; call `Refresh` after direct presentation changes                                  |
| Inspector geometry     | `ResizeViewport(size)` reuses unchanged-width payloads and request rows; `Resize(size)` refreshes native presentation                                    |
| Inspector pane caching | `ViewRetained(pattern.InspectorRevisions{Requests, Details, Logs})` retains panes independently; advance the affected revisions after mutations          |
| Native access          | Component views and existing full-refresh methods remain available; use `Invalidate` after direct edits to cached Git/JSON native styling                |

Run `BenchmarkResizeRender` alongside `BenchmarkRender` to measure the complete resize-to-output path. It covers repeated allocations, height changes, width changes and responsive breakpoint crossings. Compare against the same benchmark source on the base revision, running each executable sequentially after other tests and builds finish. These benchmarks measure generated frames; terminal emulator painting and interactive latency need separate native measurements. See [retained rendering](https://lanej.io/charmed/rendering.html) for command forwarding, snapshots and invalidation.

## [Batch native presentation](https://lanej.io/charmed/development.html#batch-native-presentation)

`runtime.Root` processes every update in order and batches presentation at 60 fps by default. `FPS` selects another positive rate; zero selects the default. One frame command remains pending while dirty, and none runs while idle. Sparse updates enqueue immediately; bursts share the remaining frame budget. Bubble Tea retains its own terminal-flush timer. Resize bursts use their final bounds; the next input sees those bounds before handling paging or selection. Scenes may expose `PresentationRevision() uint64` to identify unchanged updates. Without it, scheduling is conservative.

`Root.View` reads the completed frame; `PresentNow` and `Render` provide synchronous snapshots. Return commands from `Update` so frames run. After direct native edits, invalidate the affected component, then return `Root.Invalidate()`. Git/JSON caches retain one current output. Git input bursts defer row projection; source replacement still installs complete native content immediately. JSON selection reuses syntax until structure or presentation changes. Regression checks count preparations, bound allocations and compare fresh output, alongside ordered-burst and lifecycle tests.

## [Audit catalog performance](https://lanej.io/charmed/development.html#audit-catalog-performance)

The performance suite discovers every registered native fixture and inventories exported types, functions and view methods. Public view methods must link to a catalog workload or an explicit direct benchmark. Consumer-example references are source links, not proof of every implementation branch. Support functions without an example remain labeled separately, so the inventory does not silently equate a source reference with a measurement.

```sh
just perf --suite catalog --count 1 --benchtime 20ms
just perf --suite catalog --base origin/main --count 1 --benchtime 20ms
just perf --suite hotspots
just perf --suite profiles --count 1 --benchtime 1s
just perf --suite heap
just perf-native --samples 100 --idle-seconds 5
```

Install uv and use Python 3.11+ for these developer commands. The catalog scan is a short ranking pass; the default five 500 ms repetitions are intended for focused comparisons on a consistent machine. `--match` accepts Go's slash-separated benchmark selection expressions. Reports include raw samples, source hashes, changed-source patches, new benchmark sources, toolchain and host metadata. Choose an ignored or external `--out` directory. Baseline comparisons archive the committed library and overlay identical current benchmark sources without changing another checkout.

| Report     | Coverage and interpretation                                                                                                                                       |
|------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Catalog    | Construction, first frame, warm views, height and width resizing, update dispatch, declared states, light/contrast/monochrome and ASCII variants                  |
| Hotspots   | Collections at 100/1,000/10,000 items, payloads at 1 KB/16 KB/application limit, chart datasets at 100/1,000/10,000 points, filtering and log update batches      |
| Profiles   | CPU and allocation profiles for the selected benchmark packages; inspect them with Go's pprof tooling                                                             |
| Heap       | Process-wide live Go heap after GC across repeated resize cycles and after close; includes runtime pools and shared initialization                                |
| Native PTY | Instrumented update-to-completed-frame and input-to-first-output latency, idle CPU, terminal bytes and RSS; includes static screens, cursors, spinners and timers |

Native traces exclude startup and exit. Completed-frame records identify accepted-update counts, oldest/latest input latency and frame revision; cached reads and unchanged messages remain distinct. Aggregation retains three input-kind samples during bursts. Linux CPU samples use process ticks; other hosts report counter precision. First output is not terminal painting, and RSS is not retained Go heap. The harness verifies input counts, reports absent output separately and closes owned resources on failure. Timing reports are informational; deterministic regression checks run in the quality gate.

The manually dispatched **Native performance reports** workflow retains measurements as artifacts on Linux or macOS. Interpret the short catalog scan as a way to locate costs, then repeat the selected workloads and compare profiles before attributing gains. Full native viewport contents and scroll-offset semantics remain intact; collection updates may still require document-sized work. The guide website and terminal-emulator painting are outside these native measurements.

Data replacement and width changes can require document-sized work. Large HTTP workloads must explicitly raise the retention limit; native chart rasterization and per-cell styling also depend on allocation. Warm-view or height-only measurements do not establish a universal frame-time guarantee.

## [Publish documentation](https://lanej.io/charmed/development.html#publish-documentation)

Every same-repository documentation PR receives an isolated preview under lanej.io/charmed/pr-preview/pr-number. The publisher verifies the live revision before updating direct links in the PR description. Review those pages before merge; previews refresh on push and disappear after closure.

| Publication boundary    | Behavior                                                              |
|-------------------------|-----------------------------------------------------------------------|
| Pull request            | Build, validate and measure the static guide; retain browser evidence |
| Same-repository preview | Publish an isolated no-index snapshot and verify its revision         |
| Fork pull request       | Run checks without privileged preview publication                     |
| Main branch             | Publish the tested bundle through GitHub Pages                        |

The small browser script enhances variant tabs, mobile navigation and legacy bookmarks. Ordinary document links and navigation remain usable without JavaScript. No separate documentation server or browser build tool is required to publish the generated guide.

## [Coverage](https://lanej.io/charmed/development.html#coverage)

The inventory below distinguishes implemented native components from optional integrations. The bundled JuliaMono font preserves braille and box-drawing geometry; its [license](https://lanej.io/charmed/assets/JuliaMono-LICENSE.txt) travels with the generated assets and remains available from the published site.

## [Git fixtures](https://lanej.io/charmed/development.html#git-fixtures)

Run `go run ./cmd/workbench run git/browser` for the composed repository browser, or use `git/history`, `git/changes` and `git/worktrees` for individual organisms. All data is synthetic and supplied in memory; no Git executable or repository access is needed. Ctrl+Left/Right switches browser sections, Tab switches panes, Enter inspects a worktree, Alt+L changes layout preference, and Ctrl+L displays declared region bounds. Ctrl+E/Ctrl+Y scrolls history independently of selection.

Saved native previews: [branching history](https://lanej.io/charmed/assets/git-history.png), [status and diff inspector](https://lanej.io/charmed/assets/git-changes.png), [worktree list](https://lanej.io/charmed/assets/git-worktrees.png), and [repository browser](https://lanej.io/charmed/assets/git-browser.png).

## [Cohort measurements](https://lanej.io/charmed/development.html#cohort-measurements)

```sh
go run ./examples/cohorts
go run ./examples/catalog screen/cohorts
```

The regional example supplies temperature, energy, yield and humidity for three cohorts. Read the [cohort contract](https://lanej.io/charmed/cohorts.html) for scalar aggregation, missing observations, optional references and count-based observations.

## [Nested layouts](https://lanej.io/charmed/development.html#nested-layouts)

Run these examples to inspect columns containing independently allocated sections and a grid nested inside an inspection column. Tab and Shift+Tab move focus; Ctrl+L toggles the region map so each leaf rectangle can be inspected.

```sh
go run ./cmd/workbench run template/nested-columns
go run ./cmd/workbench run template/nested-grid
```

Both examples reflow into stacked panes when narrow and tall. Shorter allocations retain the selected host inspection and explicitly omit the host list. The [nested layout examples](https://lanej.io/charmed/templates-layout.html) show complete consumer declarations and saved wide, stacked and compact frames.

| Upstream                          | Status      | Integration                                                                                                                             |
|-----------------------------------|-------------|-----------------------------------------------------------------------------------------------------------------------------------------|
| Bubble Tea                        | implemented | One root runtime and isolated native PTY previews.                                                                                      |
| Lip Gloss                         | implemented | Semantic styles, text, cell sizing and responsive panels.                                                                               |
| Bubbles inputs                    | implemented | Text input, textarea and native cursor behavior; concrete models remain accessible.                                                     |
| Bubbles collections               | implemented | Table, list, tree, file picker and viewport.                                                                                            |
| Bubbles feedback                  | implemented | Spinner, progress, paginator, timer, stopwatch, help and native key bindings.                                                           |
| Huh                               | implemented | Themed forms, input, select, multiselect, confirm, text and note fixtures; Huh owns nested focus.                                       |
| Glamour                           | implemented | Themed Markdown and syntax-highlighted code.                                                                                            |
| Harmonica                         | implemented | Explicit spring state with reduced-motion behavior.                                                                                     |
| ntcharts core                     | implemented | Canvas, bars, heatmap, line, scatter, streamline, waveline, time series, OHLC and sparklines; native models remain accessible.          |
| Fang / Cobra                      | implemented | Themed help from Cobra command and flag definitions, native completions and Fang error presentation.                                    |
| Ultraviolet / ANSI / colorprofile | implemented | Reuse Charm's renderer; cell-aware clipping and explicit truecolor/256/16/no-color output.                                              |
| ntcharts pictures                 | partial     | Portable glyph picture rendering is implemented. URL fetching, heat pictures and high-resolution graphics integrations remain optional. |
| ntcharts companion viewers        | planned     | PDF, SVG, maps and 3D are separate integrations, outside the core dependency graph.                                                     |
| Wish                              | planned     | Optional SSH host adapter.                                                                                                              |
| Log                               | implemented | Structured log entries rendered with Charm Log into a bounded viewport; producers remain outside the UI thread.                         |
| Gum / VHS / Freeze / CharmTone    | reference   | Shell workflows, recording/export and palette integrations; not dependencies of the Go components.                                      |
| Booba / WASM                      | planned     | Native live previews and static snapshots currently avoid requiring a Bubble Tea fork.                                                  |
