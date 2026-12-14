# glossmark, an AI-DLC plugin

Runs an [AI-DLC](https://github.com/awslabs/aidlc-workflows) workflow ontology first, with [GlossMark](https://github.com/McKalvan/GlossMark):

- **Domain Design writes the ontology change** (planned concepts, manifest declarations, the plan record) before any code, and the later stages build against it.
- **Units follow boundaries.** One Unit per directory with a `.gloss.yaml`.
- **Code Generation proposes links** (`@gloss?`) as the agent it is.
- **Two checks run at the gate**: `glossmark-drift` (graph current, lint clean, no failing drift) and `glossmark-gate` (`gloss diff`). A change GlossMark classifies HARD stops the gate for a person, including under automatic Construction; AUTO and SOFT changes pass.
- **One scope**, `glossmark-increment`: requirements, curation, units, code, build and test. The contributions also apply under the core scopes that run those stages.

A project with no `glossmark.yaml` is left alone: the checks pass with a message and the stage text says to carry on without GlossMark.

Needs AI-DLC 2.12 or later and `gloss` on `PATH` (or `GLOSS`, or `.tools/bin/gloss`). `GLOSS_BASE` names the branch a change merges into when it is not `main` or `master`.

## Develop

```sh
T=<an AI-DLC tools dir, e.g. .claude/tools>
bun $T/aidlc-plugin-validate.ts .
bun $T/aidlc-plugin-build.ts . claude
bun $T/aidlc-plugin-test.ts . --install <a project with AI-DLC installed> --harness claude
```
