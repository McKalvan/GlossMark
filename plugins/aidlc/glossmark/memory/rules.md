## GlossMark

- **Ontology first.** A change that adds or alters a domain concept, a rule's value, a published name or what a boundary does is curated in the ontology before code is written. Many changes add nothing to the ontology; say so and write nothing.
- **Read before writing.** Before editing a directory, run `gloss context --dir <dir> --changed` or ask the GlossMark MCP server `concepts_for_path`. Before linking code to a concept, ask `propose_link` for the gate verdict.
- **Agents propose.** An agent writes `@gloss?` with a `conf=`, never `@gloss`, and runs every `gloss` command as `GLOSS_ACTOR=agent:<harness>`. Never record a human actor for work no human reviewed.
- **Never edit an ontology to make a link resolve.** A missing concept is proposed (`ns:NEW:Name`, then `gloss propose --from-new`) and decided by its owner.
- **HARD is a person's decision.** When `gloss diff` classifies a change HARD, state what is HARD and why, recommend, and stop for the owner. Do not restructure the change to lower its class.
- **Commit the graph with the change.** `.glossmark/graph.jsonl` and `.glossmark/ledger.jsonl` are committed in the commit that changed them; `gloss build --check` must pass.
