# Glossary

One canonical term per concept, used in code, decisions and prompts. devctx
reads this file: `**Term**: definition`, optional continuation lines, and
`_Avoid_: a, b` for rejected synonyms. Add project terms below and keep this
the only glossary (ADR-0011).

## Decisions

**Decision**: A choice recorded as an ADR in `docs/decisions/` with the
alternatives rejected and why.
**Level**: A decision's breadth, broadest first: `project`, `architecture`,
`tooling`, `code`. `refines` points from a narrower level to a broader one.
**Live**: An `accepted` decision that no accepted record supersedes. Only live
decisions appear in `docs/decisions/INDEX.md`.
**Summary**: One sentence stating the choice; shown when decisions are listed.
**Brief**: The prompt-shorthand line for a decision in `INDEX.md`, under 100
characters.
**Supersedes**: The decision this record replaces. It takes effect only when
this record is `accepted`.
**Refines**: The broader decision this one implements.
**Depends on**: A decision this one only makes sense given (same level,
horizontal).
**Affects**: Paths or globs this decision governs; how `decisions_for_path`
finds it.
**Term**: A canonical word defined in this glossary; decisions list the terms
they rely on.

## Sessions and kit

**Session**: One Claude Code run in a container with its own Git worktree on
`session/<name>`; sessions share no files, servers or indexes (ADR-0002).
_Avoid_: sandbox, run
**Worktree**: A separate checkout of the repository for one session, created
by `new-session.sh`; the main checkout is never touched.
**Kit**: The managed rules, skills, hooks and devctx that live at
`/opt/devctx-kit`; nothing from the kit is copied into the repository
(ADR-0007).
**Devctx**: The MCP server and CLI that index code and serve the decision
graph.
**Spec**: A TLA+ model in `specs/` linked to the decision it models; TLC
checks it in hooks and CI (ADR-0004).

## Project

**Glove → Webhook**: The product: build Groups, score documents, Fire webhooks.
_Avoid_: webhook-trigger, wht
**Group**: A named set of words with a webhook URL and a Threshold, stored in
SQLite (`groups`, `group_words`).
_Avoid_: word group, topic, category
**Seed**: The term(s) a user types to get Suggestions for a new Group.
**Suggestion**: A candidate word for a Group returned by the GloVe API for a
Seed, scored `1/(1+L2 distance)` in [0,1]; not comparable to scoring scores.
**GloVe API**: The remote similarity service (`$GLOVE_API/similarity`) that
produces Suggestions.
**Model**: The local GloVe vectors and word frequencies (`vectors.txt`,
`vocab_freq.json` in `MODEL_DIR`), held in RAM and used only for scoring.
_Avoid_: word2vec, model.bin
**Keyword score**: Fraction of a document's TF·IDF weight that comes from
tokens in the Group, in [0,1].
**Centroid score**: Cosine similarity between the IDF-weighted document
centroid and the Group's centroid, clipped to [0,1].
**Combined score**: alpha·Keyword score + (1−alpha)·Centroid score; compared
with the Threshold.
**Threshold**: Per-Group minimum Combined score to Fire, in [0,1], default 0.35.
**Fire**: Enqueue one best-effort POST of the score payload to a Group's
webhook URL; dropped if the queue is full, never retried.
_Avoid_: trigger, send
