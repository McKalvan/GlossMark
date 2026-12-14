---
target: reverse-engineering
plugin: glossmark
adds:
  scopes:
    - glossmark-increment
fragments:
  - anchor: before-step:2
    order: 100
---

## fragment: before-step:2

### GlossMark: read the graph before scanning the code

When the project has a `glossmark.yaml`, its graph already records what the code means, reviewed by its owners. Read it first and scan the code for what it leaves out:

- `gloss context --dir <directory the work touches> --changed` for the boundary, the concepts code there may link to, the critical ones and the open plan items.
- `gloss drift` for where code and declarations disagree today. A finding that exists before this work is context, not something this work caused.
- `gloss slice <concept>` (or the MCP tool `slice_of`) for the code, tests and declarations of the feature the work extends.

Name concepts by their CURIE (`claim:AutoApprovalLimit`) in the documents this stage writes, so later stages cite the same thing.

When the project has no `glossmark.yaml`, say so in one line and carry on without GlossMark. Adopting it is a piece of work of its own (`gloss onboard`), never a side effect of this stage.
