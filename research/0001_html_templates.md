# Research: Go html/template — embed for production, live-reload for development

Status: draft
Updated: 2026-02-06

## Objective

The project currently loads templates from disk at startup via
`web.NewTemplateCache()` (see `internal/web/templates.go`). We want to:

1. Embed templates (and likely `static/` assets) with `go:embed` so the
   production binary is self-contained.
2. Still be able to edit an HTML template, refresh the browser, and see the
   change without rebuilding the binary during development.

## Questions

1. How does `go:embed` / `embed.FS` work, and what are its constraints?
2. How do we switch the template cache from `filepath.Glob` + `ParseFiles`
   to `ParseFS` over an embedded FS?
3. What are the practical patterns for "embed in prod, live-reload in dev"?
   Which fits this project best?
4. Does `os.DirFS` work as a drop-in replacement for the dev side, so the
   same parsing code handles both modes?
5. What about the `static/` directory — should it follow the same pattern?
6. Is there tooling (air, govulture, etc.) that makes rebuild-on-save good
   enough that we don't need request-time reloading?

## Findings

### Q1 — go:embed basics and constraints

- `go:embed` is a compiler directive (Go 1.16+) that packs files into the
  binary as an `embed.FS`, which implements `fs.FS`.
  Source: https://pkg.go.dev/embed
- Key constraints:
  - Patterns may not contain `.` or `..` elements, may not begin with `/`,
    and cannot match files outside the package's directory tree.
  - Directories whose names begin with `.` or `_` are excluded unless named
    explicitly with `all:` prefix.
  - Embedded content is read-only at runtime.
  Source: https://pkg.go.dev/embed
- You can also embed a single string/[]byte, but for template trees the
  idiomatic choice is `//go:embed templates` into an `embed.FS` var.
  Source: https://go.dev/blog/embed (Go blog "Embedding files in Go")

### Q2 — Migrating the current cache to ParseFS

Current code in `internal/web/templates.go` builds the cache from disk:

```go
pages, err := filepath.Glob("templates/pages/*.html")
...
ts, err := template.New(name).ParseFiles("templates/base.html")
...
ts, err = ts.ParseFiles(page)
```

- `html/template` has `ParseFS(fsys fs.FS, patterns ...string)` which mirrors
  `ParseFiles` but reads from any `fs.FS`. Source: https://pkg.go.dev/html/template#Template.ParseFS
- `embed.FS` satisfies `fs.FS`, so the migration is mechanical:
  - embed the templates: `//go:embed templates` + `var files embed.FS` in a
    package under the project root (e.g. `internal/web` needs the pattern to
    point at files *inside its own directory* — see Constraints below).
  - `fs.Glob(files, "templates/pages/*.html")` replaces `filepath.Glob`
    (note: `fs.Glob` uses `/` separators always).
  - `template.New(name).ParseFS(files, "templates/base.html", "templates/pages/"+name)`
    replaces the two `ParseFiles` calls.
  - Base templates must be passed in the same pattern list or parsed in the
    same chain — behaviour of block/define resolution is the same as
    ParseFiles. Source: https://pkg.go.dev/html/template
- Naming gotcha: with `ParseFS`/`ParseFiles`, the template's executed name is
  the *base name of the last file parsed*. The existing code already relies on
  this (`app.render(..., "home.html")` executes by base name), and
  `template.New(name)` + ParseFS keeps the pattern the template map keys stay
  `home.html` / `login.html`. (Verified against pkg.go.dev/html/template —
  "ParseFiles ... associates the template with the base file name".)

### Q3 — Patterns for embed-in-prod + live-reload-in-dev

Three common approaches found:

**A. Runtime mode flag: always embed, re-parse from disk when dev.**
Embed once, but keep a `Dev bool` (or `GO_ENV=dev` / `-dev` flag). When
dev, render-time code re-parses the requested page from disk (or rebuilds
the whole cache per request — parsing two small templates per request is
negligible for a dev server). Source: pattern used in Alex Edwards'
"Let's Go" book (dev mode rebuilds cache on every request) — (unverified,
book is paid).

**B. Build tags: two files, one embeds, one reads disk.**
- `embed.go` with `//go:build !dev` → `//go:embed templates`; `var files fs.FS = embedFS`
- `dev.go` with `//go:build dev` → `var files fs.FS = os.DirFS(".")`
Then all downstream code uses `files` via `fs.FS` interface. Build prod with
`go build`, dev with `go build -tags dev` (or `go run -tags dev main.go`).
Source: commonly recommended on forums; (unverified — no single canonical
source).

**C. Rebuild-on-save tooling (air).**
Keep everything embedded; run `air` in dev which rebuilds + restarts the
binary on every file save (watch `templates/` too). Browser refresh then
shows changes. Source: https://github.com/air-verse/air (formerly
cosmtrek/air).

Comparison:

| | A (mode flag) | B (build tags) | C (air rebuild) |
|---|---|---|---|
| prod binary self-contained | yes | yes | yes |
| refresh shows template edit | yes, no restart | no (needs restart) | yes (after air restarts) |
| code complexity | low | low-medium (two files) | zero in code |
| risk of shipping stale/dev behaviour | low | none | none |
| works for static assets too | yes | yes | yes (with watch config) |

Note: **A and B compose well with each other**; A is the only one that gives
true "edit → refresh → see change" with no restart. The hybrid commonly used:
embed always; in dev mode ignore the embed and parse from `os.DirFS(".")`,
rebuilding the cache per request (or per render).

### Q4 — os.DirFS as the dev-side twin

- `os.DirFS(dir)` returns an `fs.FS` rooted at `dir`. Source:
  https://pkg.go.dev/os#DirFS
- Since both `embed.FS` and the value returned by `os.DirFS` satisfy `fs.FS`,
  the *same* `NewTemplateCache(fsys fs.FS)` function can serve both modes.
  `os.DirFS(".")` matches the current behaviour of the relative paths
  `templates/base.html` etc. (run from project root). Source:
  https://pkg.go.dev/io/fs
- Caveat: `os.DirFS` paths always use `/` and are relative to the root passed;
  `fs.Glob` must be used instead of `filepath.Glob` on the result.
  Source: https://pkg.go.dev/os#DirFS (notes section)

### Q5 — static/ assets

- The same `fs.FS` trick works for static files: embed once, and in dev serve
  from `os.DirFS`. `http.FileServer(http.FS(sub))` with `fs.Sub(files, "static")`
  is the standard serving pattern. Source: https://pkg.go.dev/net/http#FileServerFS /
  https://pkg.go.dev/io/fs#Sub
- `http.FS(fsys)` adapts an `fs.FS` for `http.FileServer`. Source:
  https://pkg.go.dev/net/http#FS
- No static-serving code was found in the repo yet (`grep embed|static` in
  main.go/application.go returned nothing), so this is a greenfield decision
  rather than a migration.

### Q6 — Tooling

- `air` watches files (configurable via `.air.toml`, `include_ext` / `include_dir`)
  and reruns `go run`/`go build` on save. Works, but a full process restart per
  template edit is slower than request-time parsing and loses in-memory state
  (sessions live in sqlite so that's fine here; anything in RAM would reset).
  Source: https://github.com/air-verse/air
- With Go 1.22+ `go run` itself doesn't watch anything; no first-party watcher.
  (unverified beyond tool docs)

## Constraints & Risks

- **Embed paths are relative to the package directory.** `internal/web`
  cannot `//go:embed templates` for a `templates/` dir at the repo root. Two
  options: move/create the embed var in a package at the root (e.g.
  `package files` in `files.go`), or move `templates/` under
  `internal/web/`. The current code would keep working with a root-level
  package exporting an `fs.FS`. Source: https://pkg.go.dev/embed
- **Embedded FS is read-only** — no runtime mutation; fine for templates.
  Source: https://pkg.go.dev/embed
- **Dev/prod divergence risk**: if dev parses from disk and prod from embed,
  a file that exists on disk but wasn't re-embedded (e.g. `go build` didn't
  rerun because only a .html changed) can cause "works in dev, old version
  in prod". In practice `go build` re-embeds whenever any embedded file
  changes (compiler dependency tracking). Source: https://go.dev/blog/embed
  ("Builds with embedded files are cached correctly" — (unverified wording)).
- **Working-directory dependence**: current code (and any `os.DirFS(".")`
  dev mode) requires running from the project root; the embedded prod path
  removes that fragility in production.
- Template parse errors surface at first request in per-request rebuild dev
  mode (and at startup otherwise) — same as today.

## Options Considered

1. **Hybrid (recommended so far):** always embed via `go:embed`; `Application`
   gains a `DevMode bool` (from env/flag). `render()` in dev mode re-parses
   the single requested page from `os.DirFS(".")`; prod uses the startup cache
   built from the embedded FS. Edit → save → refresh works with zero restarts.
   Trade-off: one code path in `render()` that only runs in dev.
2. **Build tags:** `//go:build dev` file swapping `fs.FS` source. Cleaner
   separation, but still needs a restart per template edit unless combined
   with per-request parsing anyway — so it solves prod-vs-dev *source*
   selection, not hot reload.
3. **air rebuilds:** zero code changes, but every template edit restarts the
   server; fine as a complement, not a substitute, for true hot reload.

## Open Questions

- Where should the `//go:embed` var live — a new root-level package (e.g.
  `files.go` in `package main` or a tiny `package ui`), or should
  `templates/` move under `internal/web/`? (Needs a decision; both are
  valid, root package is the smaller diff.)
- Should `static/` be served with the same embed/dev-switch pattern now, or
  deferred until static serving is actually added?
- Dev mode selection: env var (`APP_ENV=dev`), CLI flag (`-dev`), or
  `go:build dev` tag controlling the default? Env/flag is simplest and needs
  no special build command.
- Per-render re-parse (simplest) vs per-request cache rebuild vs mtime-check
  re-parse: for 2 templates + base, per-render parsing is almost certainly
  fast enough; confirm no measurable latency concern in dev.

## Review Log

## Conclusion
