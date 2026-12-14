---
target: requirements-analysis
plugin: glossmark
adds:
  scopes:
    - glossmark-increment
fragments:
  - anchor: before-step:10
    order: 100
---

## fragment: before-step:10

### GlossMark: requirements in the repository's vocabulary

Write each requirement in the terms of the ontology where one exists: find the ticket's words with the MCP tool `search_concepts` and use the concept's name. List the terms the ticket uses that the ontology does not have; Domain Design decides with the owner whether each becomes a concept. A requirement that changes a published value or a constraint says so, because that change will need a person.
