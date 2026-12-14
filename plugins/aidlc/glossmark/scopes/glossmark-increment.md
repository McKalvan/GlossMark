---
name: glossmark-increment
plugin: glossmark
depth: Standard
keywords:
  - glossmark
  - increment
  - ontology-first
description: One ontology-first increment - requirements, curation, units, code, build and test
skeleton: off
runner: true
existing_code: true
guard_policy: relaxed
sensors: on
learnings: on
summary_confirmation: off
plan_approval: off
collaborators: off
---

# glossmark-increment scope

One change to a repository that has adopted GlossMark, taken ontology first
(GlossMark ADR 0034): the change is curated into planned ontology entries
before any code is written, built against them, and proved with `gloss`.

## Why these stages, why skip those

It runs Reverse Engineering (which reads the GlossMark graph), Requirements
Analysis, Domain Design (the curation step), Units Generation and Delivery
Planning (one Unit per boundary), Code Generation, and Build and Test. Ideation
and Operation sit out: the increment starts from a ticket that already exists,
and shipping is the repository's own pipeline.

Plan approval and summary confirmation are off. The person is asked where
GlossMark says a person is needed: the `glossmark-gate` check blocks a gate
when `gloss diff` classifies the change HARD.

## Membership

Keyword triggers: `glossmark`, `increment`, `ontology-first`.
