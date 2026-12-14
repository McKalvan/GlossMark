# The GlossMark software factory (proposal)

Status: approved by the owner, 2026-12-14, with these decisions (section 11): AUTO and SOFT pull requests may merge on green; the corpus uses public repositories from a list the owner approves; the four open surface PRs are held until intake ranks them. Build step 1 (the spike) is partly done: section 10 records what it found and what is still open. Step 4 has its first cut: the corpus, the mechanical run and a baseline in [SCORECARD.md](SCORECARD.md). The first plugin pieces are in [`plugins/aidlc/glossmark/`](../plugins/aidlc/glossmark/). Everything else is not built yet.

Built on [AI-DLC](https://github.com/awslabs/aidlc-workflows) (AWS's AI-Driven Development Life Cycle), release 2.12.0, read at commit `2916549`. Claims about AI-DLC below come from its documentation unless section 10 says the spike confirmed them.

## 1. Goal

The factory exists to raise three properties of GlossMark, and every piece of work it accepts must say which one it moves:

| Property | Means | Measured by |
| --- | --- | --- |
| **Usability** | Someone who has adopted GlossMark gets through a task without reading the source. | Task success and hand edits in a blind trial; findings per trial; share of error messages that name the fix. |
| **Adaptability** | It fits the repository as it is: stack, layout, agent, workflow. No fork, no rewrite. | Pass rate across the corpus matrix (language × layout × agent harness); number of cases that needed a workaround. |
| **Adoptability** | The first hour pays back, each further step is optional, and leaving is cheap. | Commands and minutes from clone to first useful finding on an unmodified repository; adoption level reached without hand edits; `gloss strip` round trip. |

These three sets of measures are the **adoption scorecard** (section 5). It is the factory's product metric the way coverage is a code metric.

## 2. What is wrong with the factory today

Today's factory is implicit: an issue, an agent session, an ADR, a PR, the self-hosted `gloss` gate, and a manual re-pin of glossmark-examples. It builds a sound engine (the 2026-10-28 review found `check` and `drift` clean and correct). The four problems are in what surrounds the engine:

1. **No real adopter signal.** Validation is the project's own examples plus reviews written by agents that know the project. The two blind reviews (2026-10-18, 2026-10-28) produced the most valuable backlog the project has had, and both were one-off.
2. **Docs and examples lag.** glossmark-examples pins a commit and is re-pinned by hand (#255 needed three PRs there). README and Quickstart quote command output that nothing re-runs.
3. **The backlog is not ranked by adoption.** `docs/BACKLOG.md` ranks by risk, then by what unblocks, then by value for size, and was last ranked on 2026-10-24. The adoption tracking issue (#256) has its own order beside it. Four large open PRs (#289 to #292) each add a new surface with no evidence about which one an adopter needs first.
4. **Review load.** Every PR that touches `ontology/**`, a manifest or a workflow is HARD by `hard-paths`, and most do. HARD has stopped separating the PRs that need the owner from the ones that do not.

## 3. The design in one page

Three parts, each on AI-DLC primitives (stages, scopes, rules, sensors, knowledge, plugins):

```
            ┌────────────── adoption evidence ───────────────┐
            │ blind trials · corpus runs · lab findings ·     │
            │ external friction reports · adopter issues      │
            └───────────────┬─────────────────────────────────┘
                            ▼
   INTAKE          ranked by evidence × funnel step ÷ size     ◄── owner approves the top of the list (gate 1)
                            ▼
   CURATE          ontology-first increment (ADR 0034)         ◄── owner decides only if gloss diff says HARD (gate 2)
                            ▼
   BUILD           units by boundary, code, tests, docs
                            ▼
   PROVE           gloss check/drift/diff · examples at this commit ·
                   doc quotes re-run · corpus + blind trial → scorecard delta
                            ▼                                   ◄── owner decides only on a scorecard regression (gate 3)
   SHIP            merge · re-pin examples · release           ◄── owner approves a release (gate 4)
                            ▼
                   findings and frictions return to evidence
```

- **Part A, the `glossmark` AI-DLC plugin.** GlossMark packaged for any team that runs AI-DLC: ontology-first curation as the domain-design step, `gloss` commands as sensors. It is a product surface, and the factory builds GlossMark with it. (Section 4.)
- **Part B, the adoption evidence loop.** A corpus, a blind-adopter trial, the scorecard, and docs and examples treated as build outputs. (Sections 5 and 6.)
- **Part C, the factory's own configuration.** Four scopes, the project's rules, the intake ranking and the four human gates. (Sections 7 and 8.)

## 4. Part A: GlossMark as an AI-DLC plugin

AI-DLC already has the steps GlossMark wants to occupy. The plugin fills them through AI-DLC's contribution seam (additive changes to core stages, no fork):

| AI-DLC stage | What the plugin adds | GlossMark piece reused |
| --- | --- | --- |
| `reverse-engineering` (existing code) | Read the graph when there is one (`gloss context`, `slice_of`); when there is none, draft it (`gloss onboard`) and record the draft as proposals. | `derive-ontology`, `adopt-glossmark` skills |
| `domain-design` | The domain model is written as planned ontology entries, manifest `planned:` blocks and `.glossmark/plan.jsonl`, not as a free-form document. | `curate-increment` skill |
| `contract-design` | A contract another team consumes becomes `published:`; the stage output lists the HARD items. | published seam, GOVERNANCE.md |
| `units-generation` | One unit per boundary; a unit's remit is its manifest's allowed set. | manifests, `gloss context` |
| `code-generation` | Ask `concepts_for_path` and `propose_link` before writing; write `@gloss?`, never `@gloss`; run as `GLOSS_ACTOR=agent:<harness>`. | MCP server, agent integrations |
| `build-and-test` | Plan items closed, deviations recorded, review queue worked to the HARD items. | `review-glossmark` skill |

Sensors the plugin ships:

| Sensor | Fires | Severity | Runs |
| --- | --- | --- | --- |
| `glossmark-check` | on write of `*.gloss.yaml`, `.gloss.yaml`, files with markers | advisory | `gloss check` on the file |
| `glossmark-graph` | gate | blocking | `gloss build` leaves `.glossmark/` unchanged |
| `glossmark-drift` | gate, `build-and-test` | blocking | `gloss drift --fail-on <repository's kinds>` |
| `glossmark-gate` | gate, `domain-design` and `build-and-test` | blocking on HARD | `gloss diff --base <base>`; AUTO and SOFT pass, HARD stops for a person |
| `glossmark-plan` | gate, `build-and-test` | advisory | open, closed and overdue plan items for the increment |

`glossmark-gate` is the piece that matters most. AI-DLC's default is a human approval after every stage. With this sensor, GlossMark's own classification decides where a person is needed, so a team can run Construction under AI-DLC's autonomy grant and still be stopped at every published, constraint or critical change. That is GlossMark's pitch, delivered inside a lifecycle people already run.

The plugin also ships one scope (`glossmark-increment`: intent, requirements, curation, units, code, build and test, nothing else), the glossary and marking rules as agent knowledge, and house rules (ontology first; many tickets add nothing to the ontology; an agent never records a human actor).

Where it lives: `plugins/aidlc/glossmark/` in this repository (AI-DLC keeps its own records in a root `aidlc/` directory, so the plugin stays out of it), versioned and released with `gloss`, so plugin and binary cannot disagree. `gloss hook install --agent aidlc` will write the built plugin into a project, the same way the Claude Code plugin is written today.

Built so far: the scope, the house rules, the stage text for all six rows above, and two of the five sensors. AI-DLC fires a gate sensor once per document a stage delivers, so `glossmark-gate` and `glossmark-drift` are bound to one document, `glossmark-gate-report.md`, and run once per gate; `glossmark-drift` also does the work of `glossmark-graph`. `glossmark-check` (on write) and `glossmark-plan` are not built.

## 5. Part B: the adoption evidence loop

**The corpus.** A registry file (`adoption/corpus.tsv`, one row per case, pinned by commit) of repositories GlossMark has never been tuned on, chosen to fill a matrix: language (Go, Python, TypeScript, Java/Kotlin, mixed with SQL and IaC), layout (single service, monorepo, several repositories), and starting state (no ontology, an existing glossary or OpenAPI, AI-DLC already installed). The existing showcase and lab workspaces join it as the tuned half; results are always reported for the two halves separately, because a number measured on examples written for the tool says little.

**Mechanical run** (every PR, minutes): for each case, run the documented path (`gloss init --dry-run`, `gloss onboard`, `gloss check`, `gloss drift`, `gloss strip`) with the PR's binary and record exit codes, time, finding counts and whether any step needed a flag the Quickstart does not mention.

**Blind-adopter trial** (every PR in the `gm-surface` scope, weekly on main, before every release): a fresh agent that is given only the published README, Quickstart and the installed binary adopts one untuned case to a stated adoption level (ADR 0044) and writes a friction log in the format of `lab/ADOPTION-LOG.md` (step, what happened, kind: bug, gap, doc, ux). It has no access to this repository's source, issues or ADRs. Its log is evidence; its findings are filed as issues with a repro.

**The scorecard.** `docs/SCORECARD.md`, regenerated by the mechanical run and the latest trial, with the measures from section 1 and their change against main. A PR's description carries its delta. A regression on an untuned case is a blocking sensor: a person overrides it with a reason or the PR does not merge.

**Real adopters.** A synthetic adopter is a stand-in. Three channels bring in real ones, each cheap: a friction-report issue template in the ADOPTION-LOG format; `gloss doctor --report`, which prints a paste-ready, source-free summary (versions, counts, failing step) and sends nothing; and the case study (#270), which becomes a standing corpus case once a real repository agrees. External reports weigh more than synthetic ones in ranking (section 7).

## 6. Part B, continued: docs and examples are build outputs

- **Quoted output is re-run.** Every fenced block in README, Quickstart, the skills and the showcase READMEs that starts with `$ gloss` is executed against the named example and compared. A mismatch fails the PR that caused it. (The showcase golden files do this for `check` and `drift` already; this extends the idea to prose.)
- **The command reference is generated** from the binary (`gloss help --markdown`), so a flag cannot exist undocumented.
- **Examples are tested before merge, not after.** GlossMark CI checks out glossmark-examples and runs its showcase checks with the PR's binary. A golden diff is reported in the PR as intended or not.
- **Re-pinning is the factory's job.** On merge to main, a scheduled run opens the re-pin PR in glossmark-examples with regenerated golden files and the README tables; it merges itself when the golden diff equals the one the GlossMark PR already showed.
- **Skills are tested like code.** Each shipped skill has one corpus case it must complete; the trial harness runs it.

## 7. Part C: scopes, intake and rules

**Four scopes** (AI-DLC's unit of "how much ceremony"), replacing ad-hoc sessions:

| Scope | For | Stages that run | Human gates |
| --- | --- | --- | --- |
| `gm-friction` | A filed friction or bug with a repro | requirements (the repro as a failing corpus case or test), code, prove | none unless HARD or a scorecard regression |
| `gm-increment` | A feature inside an existing surface | intent, curation, units, code, docs, prove | HARD only |
| `gm-surface` | A new way to meet GlossMark (hosted app, IDE, portal plugin, SDK) | adds feasibility and an **adoption hypothesis** before curation, and a blind trial before merge | intent approval, HARD, trial result |
| `gm-release` | Cutting a version | full corpus, trial, scorecard, changelog, examples re-pin, plugin version | release approval |

A `gm-surface` intent states its adoption hypothesis in one sentence that can fail: "a team with no CI access reaches its first PR comment in under five minutes with the hosted app". The trial tests that sentence. The four open surface PRs (#289 to #292) would each have needed one.

**Intake ranking.** `docs/BACKLOG.md` becomes generated. Each open issue carries: the funnel step it blocks (discover, install, first finding, first PR gate, team rollout, federation, exit), its evidence (links to friction-log rows, lab findings, trial findings, external reports), and a size. Rank = gate integrity first (a gate that can be bypassed still outranks everything, as today), then evidence weight × funnel weight ÷ size, with earlier funnel steps and external evidence weighted higher. An issue with no evidence can be worked, but it sorts below every issue that has some, and the list says so. The owner approves or reorders the top of the list once a week; that single decision replaces picking work session by session.

**Rules** (AI-DLC memory, read by every stage): the existing conventions, moved out of people's heads and CONTRIBUTING files. Ontology first. Every friction ends as a lint rule, a doc fix, a sensor or a recorded decision not to act. Agents write `@gloss?` and their own actor. A changed CLI flag, output format, exit code or file format is a change to a published surface. No number in a doc without the command that produced it. AI-DLC's learning loop appends to these when the owner corrects an agent, so a correction is made once.

## 8. The four human gates

Everything else runs without the owner and is reported in one weekly digest (merged PRs with gate, scorecard delta and what the agent decided; open HARD items; trial findings).

| Gate | The owner decides | Why this one |
| --- | --- | --- |
| 1 Intake | The top of the ranked backlog, weekly; the intent of each `gm-surface` | Direction is cheap to correct here and expensive later. |
| 2 HARD | Changes `gloss diff` classifies HARD | Meaning, published names and the gate's own machinery. |
| 3 Regression | A scorecard regression on an untuned case | The factory's goal moved the wrong way. |
| 4 Release | A version | Outward and hard to take back. |

For gate 2 to carry weight again, HARD has to shrink to what it is for:

- **GlossMark's public contract becomes published concepts.** Commands, flags, exit codes, finding kinds, the graph and ledger formats, the Action's inputs and the MCP tools are bound with `published:` and `value-from:`. Changing one is HARD because the contract changed, which is the tool's own first demo applied to itself.
- **`hard-paths` narrows** to the gate machinery (`action.yml`, the workflows, `internal/gate`, `glossmark.yaml` policy). An ontology edit is then classified by what it changes, which ADR 0018 already does; planned-entry bookkeeping is already AUTO.
- **AUTO and SOFT PRs merge on green** after an independent review agent that did not write the change. This is the one change to who may merge, and it needs the owner's explicit yes (section 11).
- **An ADR is required only for a HARD change.** Other decisions live in `plan.jsonl` and the PR.

## 9. Build order

Each step is one PR and leaves the repository working.

1. **Spike.** Install AI-DLC 2.12 for Claude Code in this repository, run `aidlc doctor`, compose a stub plugin, run one `gm-friction` on a small open bug end to end. Output: section 10 answered, this document corrected.
2. **Sensors and rules.** The five `gloss` sensors, the project rules and knowledge. The factory now gates itself the way CI does.
3. **Scopes and the plugin.** The four scopes; the stage contributions of section 4; `gloss hook install --agent aidlc`; a showcase example that adopts GlossMark through the plugin.
4. **Corpus and mechanical run.** `adoption/corpus.tsv`, the runner, `docs/SCORECARD.md`, the CI job. First real baseline. *Built 2026-12-14 for the eight approved public repositories: [`adoption/run.sh`](../adoption/run.sh), [SCORECARD.md](SCORECARD.md), and a CI job that fails when the committed scorecard is out of date, so a change that moves the numbers shows the move in its own diff. Not built yet: the tuned half (showcase and lab workspaces), the starting-state axis of the matrix, the Quickstart-flag check, and the blocking regression rule; until that rule exists a worse scorecard is visible in the PR but does not stop it.*
5. **Docs as outputs.** Quoted-output check, generated command reference, examples job in GlossMark CI, the re-pin run.
6. **Blind trial.** The harness, the weekly run, findings to issues.
7. **Intake.** Issue fields, the generated backlog, the weekly digest; rank the current backlog and the four surface PRs with it.
8. **Narrow HARD.** Publish the CLI contract, narrow `hard-paths`, then (if approved) merge-on-green.

Steps 1 to 3 give a working factory; 4 to 6 give it evidence; 7 and 8 change how the owner spends time. The order can stop after any step.

## 10. What the spike found

Run on 2026-12-14 in a scratch worktree of this repository, with AI-DLC 2.12.0 for Claude Code.

| # | Question | Result |
| --- | --- | --- |
| 1 | AI-DLC installs and runs in a Claude Code cloud session | **Partly confirmed.** The native installer fails here: it verifies release provenance through `tuf-repo.github.com` and `tuf-repo-cdn.sigstore.dev`, which this environment's network does not allow. AI-DLC's documented copy channel (the runtime files copied into the project, run by Bun 1.4.4, which the cloud image has) works: sha256 verified, attestation not verifiable for the same network reason, `aidlc doctor` reports 0 problems. **Open:** its hooks and its human-presence guard have not run, because they load only in a session started with the runtime committed to the repository. |
| 2 | A blocking gate sensor stops an automatically approved gate for a person | **Half confirmed.** The sensor reports correctly: pass on AUTO, fail with the HARD changes listed, pass with a message outside a GlossMark workspace, exit 127 without `gloss`. AI-DLC's reference says a blocking gate binding then asks the person to fix or override and that no Guard Policy softens it. **Open:** that reaction has not been watched in a live workflow. |
| 3 | The plugin can live in a subdirectory of this repository | **Confirmed for authoring.** AI-DLC's own validate, build and compose-test tools accept it: valid, 0 dropped contributions, graph compiled, second compose idempotent. After `plugin sync` the engine lists `glossmark-increment` as 7 of 30 stages. **Open:** publishing. A plugin is installed from a built per-harness directory listed in a `marketplace.json`; this repository already writes a marketplace of its own for the Claude Code plugin, and the two need one catalogue name. |
| 4 | The sensor wrapper finds the project's `gloss` | **Confirmed.** `GLOSS`, then `.tools/bin/gloss`, then `PATH`. |
| 5 | What AI-DLC adds to the repository | 443 files and 16 MB (13 MB of it engine scripts under `.claude/tools/`), a `.claude/settings.json` with nine hook events and a broad edit permission, managed blocks in `.gitignore` and `.gitattributes`, and its records under `aidlc/`. Composing the plugin rewrites seven core stage files in place. With all of it staged, `gloss build --check`, `check`, `drift` and the gate stay clean, but `go test` does not: this repository is one of the sets `gloss suggest` is calibrated on, and 400 unmarked files move the measured precision until two tests fail. `glossmark.yaml` therefore excludes `.claude/**` and `aidlc/**`. (The spike first recorded that nothing needed excluding; it had not run the Go tests.) |
| 6 | Cost of a small change through AI-DLC | **Not measured.** Needs the live run of item 1. |

What remains of step 1 is one live run: commit the runtime to a branch, start a session there, take one small bug through `glossmark-increment`, and watch items 1, 2 and 6. The size in item 5 is the cost of doing that in this repository, and the owner's call.

## 11. Decisions

Taken by the owner on 2026-12-14:

1. The design is approved as a whole.
2. Pull requests `gloss diff` classifies AUTO or SOFT merge on green CI after an independent review agent. HARD changes, scorecard regressions and releases wait for the owner. (Not in effect until step 8 is built.)
3. The corpus uses public repositories pinned by commit, cloned in CI and never committed here. The owner approves the list before it is used.
4. The four open surface PRs (#289 to #292) are held until intake exists, then given an adoption hypothesis each and ranked with the rest of the backlog.

5. The AI-DLC runtime is committed on the factory's working branch only, as one commit, for the live run. Whether it reaches `main` is decided after that run.
6. The corpus is the eight public repositories in `adoption/corpus.tsv`.
