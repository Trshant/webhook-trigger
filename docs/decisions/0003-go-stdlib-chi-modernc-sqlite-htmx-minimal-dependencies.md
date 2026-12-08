---
id: "0003"
title: "Go stdlib + chi + modernc SQLite + htmx, minimal dependencies"
date: 2026-12-08
status: accepted
level: tooling
supersedes: []
depends_on: []
refines: ["0001"]
affects: ["go.mod", "go.sum", "templates/", "Dockerfile.project"]
tags: ["dependencies", "go"]
spec: []
terms: []
summary: "Go 1.25 with chi v5 routing, pure-Go modernc.org/sqlite (no cgo), html/template + htmx 1.9.11 and Pico CSS from CDN; gofmt and go vet are the lint; no new dependency without a reason."
brief: "Go 1.25 + chi + modernc sqlite (no cgo) + html/template/htmx; gofmt+vet; no new deps casually"
---

# 0003: Go stdlib + chi + modernc SQLite + htmx, minimal dependencies

## Context

The stack was already in place; onboarding confirmed it and set the
minimal-dependency tie-breaker (0001).

## Decision

- Go 1.25 (`go.mod`), module `glove`.
- Routing: `github.com/go-chi/chi/v5`. Storage: `modernc.org/sqlite`, chosen
  because it needs no cgo, so `CGO_ENABLED=0` builds work.
- UI: `html/template` from `templates/`, htmx and Pico CSS loaded from CDNs.
  No JS build step.
- Lint/format: `gofmt` and `go vet`; no golangci-lint config.

## Alternatives considered

- `mattn/go-sqlite3`: needs cgo.
- An ORM or query builder: raw `database/sql` is enough for two tables.
- A SPA frontend / JS toolchain: conflicts with minimal dependencies.
- golangci-lint: possible later; not configured today.

## Consequences

Adding a library needs a justification against the stdlib. The UI needs
internet access to the CDNs.
