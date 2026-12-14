---
id: glossmark-drift
kind: deterministic
command: bun {{HARNESS_DIR}}/tools/aidlc-sensor-glossmark.ts drift
default_severity: blocking
fire_on: gate
description: Checks that the committed GlossMark graph is current, gloss check has no errors, and gloss drift has no failing finding
category: governance
matches: "**/glossmark-gate-report.md"
input_schema:
  output_path: string
  stage_slug: string
output_schema:
  pass: boolean
  findings_count: integer
  findings: string[]
  message: string
timeout_seconds: 300
---

# glossmark-drift sensor

Runs, in the GlossMark workspace, `gloss build --check` (the graph on disk
matches the tree), `gloss check` (no lint errors) and `gloss drift` (no finding
of a failing kind). Each failing command is one finding, with its last lines.

The failing kinds are `gloss drift`'s defaults, or `GLOSS_DRIFT_FAIL_ON` when
set (the comma-separated list the repository's CI passes to `--fail-on`).
Workspace, binary and missing-binary behaviour are as for `glossmark-gate`.
