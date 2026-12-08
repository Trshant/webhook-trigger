---
id: "0002"
title: "Local scoring, remote suggestions, best-effort webhooks"
date: 2026-12-08
status: accepted
level: architecture
supersedes: []
depends_on: []
refines: ["0001"]
affects: ["cmd/server/", "internal/handlers/", "internal/scorer/", "internal/webhook/", "internal/store/"]
tags: ["architecture", "scoring", "webhook"]
spec: []
terms: ["Model", "GloVe API", "Suggestion", "Keyword score", "Centroid score", "Combined score", "Fire"]
summary: "Suggestions come only from the remote GloVe API; scoring runs locally on the Model (TF-IDF keyword + centroid cosine, blended by alpha); webhooks are fire-and-forget via a bounded queue, no retries."
brief: "Suggest→remote GloVe API; score→local Model; webhooks fire-and-forget, bounded queue, no retry"
---

# 0002: Local scoring, remote suggestions, best-effort webhooks

## Context

Commit a833e00 moved word suggestions to a remote GloVe service; the local
vectors are kept for scoring only. Webhook delivery was written as a
non-blocking worker pool.

## Decision

- `POST /groups/suggest` calls `$GLOVE_API/similarity`
  (`internal/handlers/groups.go` `fetchSimilarWords`, 10 s timeout). Default
  URL is hardcoded in `cmd/server/main.go`.
- `POST /score` uses the in-memory Model and IDF table
  (`internal/scorer`): Combined = alpha·Keyword + (1−alpha)·Centroid, `-alpha`
  flag, default 0.5.
- Groups live in SQLite (`internal/store`, WAL, `groups` + `group_words`).
- Webhooks: `internal/webhook.Dispatcher` — N workers, bounded queue; when
  the queue is full `Fire` drops and logs; one attempt with a 5 s timeout;
  non-2xx is only logged. Delivery is best-effort by design.
- UI: server-rendered `html/template` + htmx; handlers answer htmx requests
  (`HX-Redirect`, row swaps).

## Alternatives considered

- Local similarity (`Model.GetSimilarWords`) for Suggestions: replaced by the
  remote API; not kept as a fallback (see 0006).
- Retries / persistent outbox for webhooks: not wanted; adding them would be a
  new decision (and a TLA+ spec, as it adds retry semantics).

## Consequences

Suggest fails when the GloVe API is unreachable; scoring does not. A missed
webhook is lost silently apart from the log line. Changing the
retry/queueing behaviour supersedes this record.
