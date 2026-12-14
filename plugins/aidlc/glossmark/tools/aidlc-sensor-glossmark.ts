// aidlc-sensor-glossmark.ts - the GlossMark sensors (glossmark plugin).
//
//   bun aidlc-sensor-glossmark.ts gate  --stage <slug> --output-path <path>
//   bun aidlc-sensor-glossmark.ts drift --stage <slug> --output-path <path>
//
// Each prints one JSON line with a boolean `pass` and exits 0 whether the check
// passes or fails, as the sensor contract asks. Exit 127 means gloss is not
// installed. Self-contained: no import of a core tool.
import { spawnSync } from "node:child_process";
import { existsSync } from "node:fs";
import { dirname, join, resolve } from "node:path";

interface Result {
  pass: boolean;
  findings_count: number;
  findings: string[];
  message: string;
  gate?: string;
  base?: string;
}

function emit(r: Result): never {
  process.stdout.write(`${JSON.stringify(r)}\n`);
  process.exit(0);
}

function workspaceRoot(): string | null {
  for (let dir = resolve(process.env.AIDLC_PROJECT_DIR || process.cwd()); ; dir = dirname(dir)) {
    if (existsSync(join(dir, "glossmark.yaml"))) return dir;
    if (dirname(dir) === dir) return null;
  }
}

function run(cmd: string, args: string[], cwd: string) {
  const p = spawnSync(cmd, args, { cwd, encoding: "utf-8", maxBuffer: 64 * 1024 * 1024 });
  return { missing: (p.error as NodeJS.ErrnoException | undefined)?.code === "ENOENT", status: p.status, out: p.stdout || "", err: p.stderr || "" };
}

function glossBinary(root: string): string {
  if (process.env.GLOSS) return process.env.GLOSS;
  const pinned = join(root, ".tools", "bin", "gloss");
  return existsSync(pinned) ? pinned : "gloss";
}

function tail(text: string, lines: number): string {
  return text.trim().split("\n").slice(-lines).join("\n");
}

function baseRef(root: string): string | null {
  const candidates = process.env.GLOSS_BASE ? [process.env.GLOSS_BASE] : ["origin/main", "origin/master", "main", "master"];
  for (const ref of candidates) {
    if (run("git", ["rev-parse", "--verify", "--quiet", `${ref}^{commit}`], root).status === 0) return ref;
  }
  return null;
}

function gate(root: string, gloss: string): never {
  const base = baseRef(root);
  if (!base) emit({ pass: false, findings_count: 1, findings: ["no base ref found: set GLOSS_BASE to the branch this change will merge into"], message: "gloss diff needs a base" });
  const args = ["diff", "--base", base, "--format", "json", "--fail-on", "none"];
  if (process.env.GLOSS_ACTOR) args.push("--actor", process.env.GLOSS_ACTOR);
  const p = run(gloss, args, root);
  if (p.missing) process.exit(127);
  let report: { gate?: string; changes?: { gate?: string; msg?: string; reasons?: string[]; path?: string }[] | null };
  try {
    report = JSON.parse(p.out);
  } catch {
    process.stderr.write(`aidlc-sensor-glossmark: gloss diff printed no JSON (exit ${p.status})\n${tail(p.err || p.out, 10)}\n`);
    process.exit(1);
  }
  const cls = report.gate || "AUTO";
  const hard = (report.changes || []).filter((c) => c.gate === "HARD").map((c) => `${c.msg || "change"} [${(c.reasons || []).join("; ")}]${c.path ? ` (${c.path})` : ""}`);
  if (cls !== "HARD") emit({ pass: true, findings_count: 0, findings: [], gate: cls, base, message: `gloss diff against ${base}: ${cls}` });
  emit({
    pass: false,
    findings_count: Math.max(hard.length, 1),
    findings: hard.length ? hard : ["gloss diff classifies the change HARD"],
    gate: cls,
    base,
    message: `gloss diff against ${base}: HARD. A named person decides: fix the change, or override with the reason.`,
  });
}

function drift(root: string, gloss: string): never {
  const findings: string[] = [];
  const steps: [string, string[]][] = [
    ["gloss build --check", ["build", "--check"]],
    ["gloss check", ["check"]],
    ["gloss drift", process.env.GLOSS_DRIFT_FAIL_ON ? ["drift", "--fail-on", process.env.GLOSS_DRIFT_FAIL_ON] : ["drift"]],
  ];
  for (const [name, args] of steps) {
    const p = run(gloss, args, root);
    if (p.missing) process.exit(127);
    if (p.status !== 0) findings.push(`${name} failed (exit ${p.status}):\n${tail(`${p.out}\n${p.err}`, 25)}`);
  }
  emit({
    pass: findings.length === 0,
    findings_count: findings.length,
    findings,
    message: findings.length ? "the GlossMark graph, lint or drift check failed" : "graph current, check clean, no failing drift",
  });
}

export function main(argv: string[]): void {
  const mode = argv[0];
  if (mode !== "gate" && mode !== "drift") {
    process.stderr.write("usage: aidlc-sensor-glossmark.ts gate|drift --stage <slug> --output-path <path>\n");
    process.exit(2);
  }
  const root = workspaceRoot();
  if (!root) emit({ pass: true, findings_count: 0, findings: [], message: "no glossmark.yaml at or above the project: GlossMark is not adopted here" });
  const gloss = glossBinary(root);
  if (mode === "gate") gate(root, gloss);
  drift(root, gloss);
}

if (import.meta.main) main(process.argv.slice(2));
