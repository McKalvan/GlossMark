---
target: domain-design
plugin: glossmark
adds:
  scopes:
    - glossmark-increment
  produces:
    - glossmark-gate-report
  sensors:
    - glossmark-drift
    - glossmark-gate
fragments:
  - anchor: before-step:4
    order: 100
  - anchor: before-step:7
    order: 110
---

## fragment: before-step:4

### GlossMark: the design is the ontology change

In a project with a `glossmark.yaml`, the domain model of this change is written into the ontology, ahead of the code (GlossMark ADR 0034), following the `curate-increment` skill when it is installed:

1. Ask the owner, in this order, about scope (which boundaries), processes, concepts, which boundary owns each mechanism, what other teams will need (the published seam), who reads the feature's view, and where a mistake is costly. These are this stage's questions; ask them through the stage's questions file.
2. Write the answers as ontology entries with `planned: { by: YYYY-MM-DD, ticket: <uri> }`, manifest `planned:` blocks, a view, and one `brief` and one `decision` line per entry in `.glossmark/plan.jsonl`.
3. Write no code, no markers and no `proposed:` entries.

The component catalogue this stage produces then describes those entries: each component names the boundary that owns it and the concepts it realizes, by CURIE. Many changes add nothing to the ontology. When this one does not, say so, write no ontology change, and record that as the decision.

## fragment: before-step:7

### GlossMark: the gate report

Run `gloss build`, `gloss check`, `gloss drift` and `gloss diff --base <the branch this merges into>`. Write `glossmark-gate-report.md`: the gate class (AUTO, SOFT or HARD), each HARD change with why GlossMark calls it HARD and what you recommend, the namespace version bumps `gloss diff` asked for, and the plan items now open with their deadlines. With no ontology change, the report says so in one line.

The `glossmark-drift` and `glossmark-gate` checks run the same commands when the gate opens. A HARD change stops the gate for the owner: present the report and their two choices, change it or approve it with a reason. Do not reshape a change to lower its class.
