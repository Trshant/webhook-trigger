---
id: "0006"
title: "Do not extend legacy word2vec save/load and local similarity"
date: 2026-12-08
status: accepted
level: code
supersedes: []
depends_on: []
refines: ["0002"]
affects: ["internal/word2vec/model.go", "internal/word2vec/inference.go", "implementation.md"]
tags: ["legacy", "guardrail"]
spec: []
terms: ["Model", "GloVe API", "Suggestion"]
summary: "Binary model save/load (SaveModel, LoadModel, saveBinary, loadBinary, SaveWord2VecText) and local MostSimilar/GetSimilarWords are dead code: do not extend or call them; Suggestions go only through the GloVe API."
brief: "Do not extend word2vec binary save/load or local GetSimilarWords; suggestions = GloVe API only"
---

# 0006: Do not extend legacy word2vec save/load and local similarity

## Context

Commit 9adc8b2 removed training, but `internal/word2vec/model.go` still holds
the binary save/load path, and a833e00 made local `MostSimilar` /
`GetSimilarWords` unused outside tests. `implementation.md` is the (executed)
plan for that removal. The package name `word2vec` is legacy: the vectors are
GloVe.

## Decision

Treat these as dead code: do not call or extend them. The server only uses
`LoadWord2VecTextWithFreq`, `Tokenize` and the `Model` vectors for scoring.
Suggestions go only through the GloVe API.

## Alternatives considered

- Keep local similarity as a fallback when the GloVe API is down: rejected;
  one source of Suggestions.
- Delete the code during onboarding: deferred to a separate cleanup task.

## Consequences

A future cleanup may delete them (and `implementation.md`) without a new
decision. Renaming the package is allowed but not required.
