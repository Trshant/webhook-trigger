---
id: "0007"
title: "Inferred: trusted local deployment, own GloVe API, unaligned score scales"
date: 2026-12-08
status: proposed
level: architecture
supersedes: []
depends_on: ["0002"]
refines: ["0001"]
affects: ["internal/handlers/", "cmd/server/main.go"]
tags: ["assumptions", "security"]
spec: []
terms: ["GloVe API", "Suggestion", "Combined score"]
summary: "Unconfirmed: the app runs only where users are trusted (no auth/proxy), the GloVe API is the owner's and serves vectors equivalent to the Model, and the Suggestion score scale differs from scoring by accident."
brief: "Proposed: no auth (trusted deploy); GloVe API ≈ local Model; suggest vs score scales differ"
---

# 0007: Inferred: trusted local deployment, own GloVe API, unaligned score scales

## Context

Onboarding could not confirm these from the code; they are recorded so they
are not silently relied on.

## Decision (proposed)

- No auth and no known reverse proxy: the app is assumed to run in a trusted,
  local-only setting. Anyone who can reach it can edit Groups and trigger
  webhooks to arbitrary URLs.
- The GloVe API (`europe-north1` Cloud Run) is the owner's service and serves
  vectors equivalent to the local Model, so a suggested word is likely in the
  scoring vocabulary.
- Suggestions show `1/(1+L2 distance)` (`groups.go` `fetchSimilarWords`)
  while scoring uses clipped cosine. Both are 0–1 but not comparable; this is
  accidental and unifying them is a future task.

## Alternatives considered

- Add auth now: out of scope for onboarding.
- Treat the scales as intentionally different: no evidence either way.

## Consequences

Exposing the app publicly, or changing the GloVe service, needs this record
confirmed or superseded first.
