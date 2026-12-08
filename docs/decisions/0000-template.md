---
id: "{{id}}"
title: "{{title}}"
date: {{date}}
status: proposed            # proposed | accepted | superseded | deprecated | rejected
level: {{level}}            # see levels.yaml
supersedes: []              # ids this replaces; on accepting this, set theirs to superseded (check fails otherwise)
depends_on: []              # ids this only makes sense given
refines: {{refines}}        # broader decision(s) this implements; `devctx decisions new` fills in a list
affects: []                 # paths or globs this governs, e.g. services/billing/, "**/*.sql"
tags: {{tags}}
spec: []                    # TLA+ spec(s) modelling this, e.g. specs/JobQueue.tla
terms: []                   # docs/GLOSSARY.md terms this relies on; shown with the record
summary: ""                 # one sentence stating the choice; it goes into the index
# brief (< 100 chars, prompt shorthand) is this record's line in INDEX.md.
brief: ""
---

# {{id}}: {{title}}

## Context

What problem or constraint forced a choice.

## Decision

What we chose.

## Alternatives considered

What we rejected and why. This is the part most needed months later.

## Consequences

What this makes easier, harder, or commits us to.
