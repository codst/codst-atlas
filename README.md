# CODST ATLAS

A static knowledge archive and personal notebook engine written in Go, indexed with Pagefind, and deployed to Cloudflare Pages.

## Local Development

Build the site and run the built-in Go dev server (serves `./public` on `http://localhost:8080`):

```sh
go run ./cmd/atlas serve
```

Build the static site and generate the Pagefind full-text search index into `./public`:

```sh
make build
```

Other useful commands:

```sh
# Build HTML, sitemap.xml, robots.txt, and processed media only
go run ./cmd/atlas build

# Build and serve via Python HTTP server on http://localhost:8000
make serve

# Run all unit tests
go test ./...
```

Set `ATLAS_BASE_URL` (default: `https://codst-atlas.pages.dev`) to override the canonical domain used in `sitemap.xml`, `robots.txt`, and `<head>` metadata:

```sh
ATLAS_BASE_URL="https://example.com" go run ./cmd/atlas build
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

## CI/CD Deployment (Cloudflare Pages)

Pushes to `main` automatically run `go test -v ./...`, build the site, index it with Pagefind, and deploy `./public` to Cloudflare Pages via [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml).

### GitHub Repository Configuration

In your GitHub repository, open **Settings → Secrets and variables → Actions** and configure:

1. **Repository secrets** (*Secrets* tab):
   - `CLOUDFLARE_API_TOKEN`: A Cloudflare API token with **Cloudflare Pages: Edit** permission.
   - `CLOUDFLARE_ACCOUNT_ID`: Your Cloudflare account ID from the Cloudflare dashboard.
2. **Repository variables** (*Variables* tab, optional):
   - `ATLAS_BASE_URL`: Custom canonical site URL (e.g. `https://atlas.example.com`). If omitted, builds default to `https://codst-atlas.pages.dev`.
