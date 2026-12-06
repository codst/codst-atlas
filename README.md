# CODST ATLAS

A static knowledge archive and personal notebook engine written in Go, indexed with Pagefind, and deployed to GitHub Pages.

## Local Development

Build the site and run the built-in Go dev server (serves `./public` on `http://localhost:8080` with root `/` links):

```sh
go run ./cmd/atlas serve
```

Build the static site and generate the Pagefind full-text search index into `./public` (defaults to `https://codst.github.io/codst-atlas` unless `ATLAS_BASE_URL` is overridden):

```sh
make build
```

Other useful commands:

```sh
# Build HTML, sitemap.xml, robots.txt, and processed media only
go run ./cmd/atlas build

# Build for root '/' and serve via Python HTTP server on http://localhost:8000 (with Pagefind search)
make serve

# Run all unit tests
go test ./...
```

Set `ATLAS_BASE_URL` (default: `https://codst.github.io/codst-atlas`) to override the canonical domain and optional URL subpath used in links, assets, `sitemap.xml`, `robots.txt`, and `<head>` metadata:

```sh
ATLAS_BASE_URL="http://localhost:8080" go run ./cmd/atlas build
```

## Content Authoring

### Directory Structure

```text
content/
  _index.md       # Home page (/)
  identity/       # Section I: Identity (/identity/)
  works/          # Section II: CODST WORKS (/works/)
  computing/      # Section III: Computing (/computing/)
  creative/       # Section IV: Creative (/creative/)
  library/        # Section V: Library (/library/)
static/
  images/         # Source images (downscaled; *.riso.* converted to halftones)
  style.css       # Site stylesheet
templates/        # Go html/template layouts (base, home, article, list, search)
```

- Any `*.md` file inside a section folder (e.g. `content/computing/my-note.md`) builds to `/<section>/<slug>/index.html`.
- An `_index.md` or `index.md` inside a section folder overrides the auto-generated section index page.

### Frontmatter Schema

Every Markdown file must begin and end its YAML frontmatter block with `---`:

```yaml
---
title: "Entry Title"
description: "Short one-sentence summary used in index listings and SEO meta tags."
section: "computing"
tags: ["systems", "go"]
status: "seed"       # e.g. seed, draft, evergreen
created: 2026-11-28
updated: 2026-11-28
---
```

### Bidirectional `[[wikilinks]]`

Link between entries using `[[Target]]` or `[[Target|Custom Label]]`:

- Targets match case-insensitively against page titles, slugs, or `section/slug` paths (spaces and hyphens are interchangeable).
- Resolved links automatically populate **Outgoing References** and **Linked From** backlinks on connected pages.
- Links inside inline code spans (`` `[[example]]` ``) and fenced code blocks are ignored.
- Unresolved targets log a `[WARN]` during build and render as `<span class="broken-link">`.

### `.riso.` Image Processing

Place `.png`, `.jpg`, or `.jpeg` images inside `static/images/`:

- All images wider than `1000px` are proportionally downscaled during build.
- Filenames containing `.riso.` (case-insensitive, e.g. `diagram.riso.png` or `sketch.riso.jpg`) are automatically converted into 2-color Risograph halftone prints (`*.riso.png`) in `public/static/images/`.

## CI/CD Deployment (GitHub Pages)

Pushes to `main` automatically run `go test -v ./...`, build the site with `ATLAS_BASE_URL` from `actions/configure-pages` (defaulting to `https://codst.github.io/codst-atlas`), index it with Pagefind, upload `./public`, and deploy to GitHub Pages via [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml).

### Enabling GitHub Pages in Repository Settings

1. Open your GitHub repository → **Settings → Pages**.
2. Under **Build and deployment**, set **Source** to **GitHub Actions** (not *Deploy from a branch*).
3. Push to `main` (or trigger **Deploy to GitHub Pages** manually from the **Actions** tab) to publish to `https://codst.github.io/codst-atlas/`.
