---
id: "0004"
title: "Model vectors are mounted at MODEL_DIR, not committed"
date: 2026-12-08
status: accepted
level: tooling
supersedes: []
depends_on: []
refines: ["0002"]
affects: ["model/", "cmd/server/main.go", "Dockerfile.project"]
tags: ["model", "deploy"]
spec: []
terms: ["Model"]
summary: "vectors.txt and vocab_freq.json are provided by mounting a directory at MODEL_DIR; the committed symlinks into /home/trshant/glove/... are a local-machine artefact, not the delivery mechanism."
brief: "Model files: mount at MODEL_DIR (vectors.txt + vocab_freq.json); never commit vectors"
---

# 0004: Model vectors are mounted at MODEL_DIR, not committed

## Context

`model/vectors.txt` and `model/vocab_freq.json` are committed as symlinks to
`/home/trshant/glove/case_data/IMDB/…`, which exist only on the owner's
machine. The server `log.Fatal`s without them, so it cannot start in a
container or fresh clone.

## Decision

The Model is delivered by mounting a directory containing `vectors.txt` and
`vocab_freq.json` and pointing `MODEL_DIR` (or `-model`) at it.

## Alternatives considered

- Commit the full vectors: too large, and tied to one corpus (IMDB).
- Commit a small sample vectors file for dev/tests: rejected for now; may be
  revisited if end-to-end tests are added.

## Consequences

A session without the mount cannot run the server, only the unit tests.
Replacing the symlinks with a gitignore/README note is a follow-up task.
