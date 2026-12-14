---
target: units-generation
plugin: glossmark
adds:
  scopes:
    - glossmark-increment
fragments:
  - anchor: before-step:5
    order: 100
---

## fragment: before-step:5

### GlossMark: one Unit per boundary

Cut Units along GlossMark boundaries (directories with a `.gloss.yaml`): a Unit changes code under one boundary and names it. Its remit is what that manifest allows, including the `planned:` block Domain Design wrote, and the plan items it closes are listed in the Unit. A Unit that needs code under a second boundary is two Units with a dependency, or a sign the curation put a mechanism in the wrong boundary; raise it instead of working around it.
