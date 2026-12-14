---
id: glossmark-gate
kind: deterministic
command: bun {{HARNESS_DIR}}/tools/aidlc-sensor-glossmark.ts gate
default_severity: blocking
fire_on: gate
description: Runs gloss diff against the base branch; passes on AUTO and SOFT, stops the gate for a person when the change is HARD
category: governance
matches: "**/glossmark-gate-report.md"
input_schema:
  output_path: string
  stage_slug: string
output_schema:
  pass: boolean
  findings_count: integer
  findings: string[]
  gate: string
  base: string
  message: string
timeout_seconds: 300
---

# glossmark-gate sensor

Runs `gloss diff --base <base> --format json` in the GlossMark workspace and
reads the gate class GlossMark assigns the working tree's change.

- **AUTO, SOFT**: pass.
- **HARD**: fail, with one finding per HARD change. Bound as blocking, so the
  stage gate does not open until a person fixes the change or records an
  override: the override is the named person's decision GlossMark asks for.

The sensor does not read the report it fires on. `glossmark-gate-report.md` is
the stage's account of the gate for the reader; the sensor runs `gloss` again,
so the verdict is the tool's and not the agent's.

The base is `GLOSS_BASE` when set, otherwise `origin/main`, `origin/master`,
`main` or `master`, whichever exists first. `gloss` is `GLOSS` when set,
otherwise `.tools/bin/gloss` in the workspace, otherwise `gloss` on `PATH`.
A repository with no `glossmark.yaml` passes with a message: it has not
adopted GlossMark. A missing `gloss` binary exits 127, which a blocking
binding does not accept as a pass.
