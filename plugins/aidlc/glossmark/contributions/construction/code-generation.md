---
target: code-generation
plugin: glossmark
adds:
  scopes:
    - glossmark-increment
fragments:
  - anchor: before-step:4
    order: 100
---

## fragment: before-step:4

### GlossMark: link what you write

In a project with a `glossmark.yaml`:

- Before editing a file, ask the MCP tool `concepts_for_path` (or run `gloss context --dir <dir>`) which concepts it is about and which are critical.
- Mark each public surface you add or change with one `@gloss? <relation> <concept> conf=<0..1>` comment. Ask `propose_link` first: it answers with the gate class before the code exists. Write `@gloss?`, never `@gloss`; accepting is a reviewer's act.
- Run every `gloss` command as `GLOSS_ACTOR=agent:<this harness>`.
- A concept the plan does not have is a deviation. Do not add it to the ontology to make a link resolve: write `ns:NEW:Name`, record a `deviation` line in `.glossmark/plan.jsonl`, and say so in the code summary.
- After the code, run `gloss build` and commit `.glossmark/` with the change. A plan item your code closes is reported by `gloss drift` as `planned-closed`; drop its `planned:` key with `gloss accept --planned <curie>`.
