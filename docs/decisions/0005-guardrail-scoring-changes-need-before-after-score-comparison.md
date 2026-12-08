---
id: "0005"
title: "Guardrail: scoring changes need before/after score comparison"
date: 2026-12-08
status: accepted
level: code
supersedes: []
depends_on: []
refines: ["0002"]
affects: ["internal/scorer/", "internal/word2vec/tokenizer.go", "internal/handlers/score.go"]
tags: ["scoring", "guardrail"]
spec: []
terms: ["Keyword score", "Centroid score", "Combined score", "Threshold", "Fire"]
summary: "The scoring math (tokenizer, IDF normalisation, centroid, alpha, default threshold 0.35) is the most brittle part; any change must show before/after scores on sample documents, not just passing unit tests."
brief: "Scoring is brittle: tokenizer/IDF/centroid/alpha/threshold changes need before/after scores"
---

# 0005: Guardrail: scoring changes need before/after score comparison

## Context

Thresholds on existing Groups were tuned against the current scoring and one
vector set. A small change to tokenization, IDF normalisation, centroid
weighting, alpha or the default threshold changes which Groups Fire for every
document, and the unit tests would still pass.

## Decision

Before merging a change to `internal/scorer`, `word2vec.Tokenize`, the
`-alpha` default or `defaultThreshold`, score a fixed set of sample documents
against the existing Groups before and after, and show the differences in
Keyword, Centroid and Combined score and in which Groups Fire.

## Alternatives considered

- Rely on `scorer_test.go`: it checks shapes and ranges, not stability.
- Freeze scoring entirely: too strict; changes are allowed with evidence.

## Consequences

Scoring changes cost an extra manual step. A small committed sample-document
set would make this cheaper (follow-up).
