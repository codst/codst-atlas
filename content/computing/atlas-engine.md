---
title: "Inside the CODST ATLAS Go Engine"
description: "How a zero-dependency static compiler turns Markdown and wikilinks into fast HTML."
created: "2026-12-01"
updated: "2026-12-01"
status: "evergreen"
tags: ["go", "architecture", "static-site"]
---

Instead of relying on heavy JavaScript frameworks or external CMS databases, this site compiles directly from `content/` using Go's standard `html/template` and Goldmark.

Key design choices:
- Bidirectional `[[wikilink]]` resolution with automatic backlink injection (see [[now]]).
- Zero-cost static full-text search via Pagefind shards at `/search/`.
- Dynamic 37signals-inspired color rotation without external stylesheets.

Hello! im just testing
