---
target: build-and-test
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
  - anchor: after-step:9
    order: 100
---

## fragment: after-step:9

### GlossMark: prove the increment

In a project with a `glossmark.yaml`, after the build and tests:

1. `gloss build && gloss check`, then `gloss drift`. Fix what this work caused; a failing finding is a failed build.
2. Work the review queue (`gloss review`, or the `review-glossmark` skill): decide the AUTO and SOFT items, leave a recommendation on each HARD one.
3. `gloss diff --base <the branch this merges into>`.
4. Write `glossmark-gate-report.md`: the gate class; each HARD change with why and your recommendation; plan items closed, still open and overdue; deviations from the plan and how each was settled (absorbed, reopened or reverted); the proposals left for a reviewer.

The `glossmark-drift` and `glossmark-gate` checks run the same commands when the gate opens, so the report cannot say more than the tool does. A HARD change stops the gate for the owner even when Construction runs automatically.
