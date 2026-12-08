---
id: "0001"
title: "Glove to Webhook: scope and non-negotiables"
date: 2026-12-08
status: accepted
level: project
supersedes: []
depends_on: []
refines: []
affects: ["**"]
tags: ["scope"]
spec: []
terms: ["Group", "Seed", "Suggestion", "Fire", "Model"]
summary: "Glove → Webhook is one Go process with SQLite: build Groups from a Seed via suggestions, score documents against all Groups, Fire webhooks above threshold; minimal dependencies win ties."
brief: "Scope: one Go process + SQLite; groups→score docs→fire webhooks; minimal deps win ties"
---

# 0001: Glove to Webhook: scope and non-negotiables

## Context

The repository (`module glove`, repo `webhook-trigger`) had no written goals.
Onboarding settled what the product is and what dictates its design.

## Decision

- Product name: **Glove → Webhook**.
- Purpose: build named Groups of words from a Seed (Suggestions from the GloVe
  API, or an imported word list), score incoming documents against every
  Group, and Fire the Group's webhook when the Combined score crosses its
  Threshold.
- Shape: a single process with an embedded SQLite file; the Model's vocabulary
  is held in RAM. No other non-functional constraints (no memory ceiling,
  residency or latency target) are set.
- Tie-breaker for new features: **minimal dependencies** (stdlib, chi, htmx).
- Verifying a change: `go test ./...` and then a manual run — suggest a
  Group, score a document, and see the webhook arrive at a webhook.site
  receiver. The tests cover scorer, store, tokenizer and dispatcher units only;
  handlers, the GloVe API and real webhook delivery are untested.

## Alternatives considered

- Tie-breaker "maximum type safety" or "fast local iteration": rejected; the
  owner prefers a small dependency surface.
- Multi-service split or an external database: not needed at this scale.

## Consequences

New dependencies need a reason a stdlib solution cannot meet. A green unit
suite is not proof a change works end to end.
