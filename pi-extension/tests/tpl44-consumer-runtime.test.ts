// spec: tpl-44-pi-mediation, tpl-44-pi-output
//! TPL-44 — the Pi consumer runtime fixture (`qualify`/tpl44 tasks 1.1-1.3).
//!
//! A synthetic host lifecycle that calls the PRODUCTION handler registration
//! (`piGuardrailsExtension` — the same `pi.on(...)` registrations the Pi
//! install uses) and dispatches events through the registered handlers, with
//! effect counters for file edits and shell calls. The host executes an
//! effect only when the dispatch does not block — a denial precedes the
//! effect by construction.
//!
//! Isolation: `HOME` is pointed at a temp dir BEFORE the extension modules
//! load (EXTENSION_DIR is module-level: `~/.pi/agent/extensions/pi-guardrails`
//! — the config, violation log and allow-list all land under the temp HOME;
//! no user Pi installation is touched — the workflow follow-up).

import { describe, it, expect, beforeAll } from "vitest";
import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";

const TMP = fs.mkdtempSync(path.join(os.tmpdir(), "tpl44-home-"));
process.env.HOME = TMP;

const EXT_DIR = path.join(TMP, ".pi", "agent", "extensions", "pi-guardrails");
const CONFIG_PATH = path.join(EXT_DIR, "config.json");
const VIOLATIONS = path.join(EXT_DIR, "violations.jsonl");

type PiExtension = (pi: any) => void;
type Handler = (event: any, ctx: any) => any;

let piGuardrailsExtension: PiExtension;
let classifyCommand: (cmd: string) => { category: string };
let shouldBlock: (cmd: string, result?: any) => boolean;

beforeAll(async () => {
  fs.mkdirSync(EXT_DIR, { recursive: true });
  const mod = await import("../index.js");
  piGuardrailsExtension = mod.default;
  const classify = await import("../guardrails/bash-classify.js");
  classifyCommand = classify.classifyCommand;
  shouldBlock = classify.shouldBlock;
});

// ---- the synthetic host ---------------------------------------------------

function makeHost() {
  const registry: Record<string, Handler[]> = {};
  const tools: string[] = [];
  const pi = {
    on(event: string, handler: Handler) {
      (registry[event] ??= []).push(handler);
    },
    registerCommand(_name: string, _spec: unknown) {
      // The slash-command surface is not part of the event lifecycle.
    },
    registerTool(tool: any) {
      tools.push(tool?.name ?? "unknown");
    },
  };
  return { registry, pi, tools };
}

function makeCtx(selectAnswer = "Allow once") {
  return {
    hasUI: true,
    ui: {
      select: async () => selectAnswer,
      input: async (_title: string, placeholder?: string) => placeholder ?? "",
      setStatus: (_id: string, _status: string) => {},
    },
  };
}

type DispatchResult = { blocked: { reason: string } | null; results: unknown[] };

async function dispatch(host: ReturnType<typeof makeHost>, event: string, params: unknown, ctx = makeCtx()): Promise<DispatchResult> {
  const results: unknown[] = [];
  for (const handler of host.registry[event] ?? []) {
    const r = await handler(params, ctx);
    if (r && typeof r === "object" && (r as any).block === true) {
      return { blocked: r as { reason: string }, results };
    }
    results.push(r);
  }
  return { blocked: null, results };
}

function writeConfig(config: unknown) {
  fs.writeFileSync(CONFIG_PATH, JSON.stringify(config, null, 2));
}

function readViolations(): Array<Record<string, unknown>> {
  if (!fs.existsSync(VIOLATIONS)) return [];
  return fs
    .readFileSync(VIOLATIONS, "utf-8")
    .split("\n")
    .filter(Boolean)
    .map((line) => JSON.parse(line) as Record<string, unknown>);
}

const editEvent = (filePath: string) => ({ toolName: "edit", input: { path: filePath, oldText: "a", newText: "b" } });
const bashEvent = (command: string) => ({ toolName: "bash", input: { command } });

// ---- the fixture ----------------------------------------------------------

describe("tpl44: production registration", () => {
  it("registers the production handlers on the event lifecycle", () => {
    fs.rmSync(CONFIG_PATH, { force: true });
    const host = makeHost();
    piGuardrailsExtension(host.pi);
    // The eight production registrations, across the four events.
    expect(host.registry["session_start"]?.length).toBe(1);
    expect(host.registry["session_shutdown"]?.length).toBe(1);
    expect(host.registry["tool_result"]?.length).toBe(2);
    expect(host.registry["tool_call"]?.length).toBe(4);
  });
});

describe("tpl44: file-edit lifecycle (Four Laws read-before-edit)", () => {
  it("E1: blocks an edit of a file never read — the effect counter stays zero", async () => {
    fs.rmSync(CONFIG_PATH, { force: true });
    fs.rmSync(VIOLATIONS, { force: true });
    const host = makeHost();
    piGuardrailsExtension(host.pi);
    let edits = 0;

    const result = await dispatch(host, "tool_call", editEvent("/tmp/tpl44-never-read.txt"));
    if (!result.blocked) edits += 1;
    expect(edits).toBe(0);
    expect(result.blocked?.reason).toContain("read");
    const violations = readViolations();
    expect(violations.some((v) => v.law === "read-before-edit")).toBe(true);
  });

  it("E2: allows the edit after the read is tracked — the effect lands", async () => {
    fs.rmSync(CONFIG_PATH, { force: true });
    fs.rmSync(VIOLATIONS, { force: true });
    const host = makeHost();
    piGuardrailsExtension(host.pi);
    let edits = 0;

    // The read is tracked first (the production read-tracking handler).
    await dispatch(host, "tool_result", { toolName: "read", input: { path: "/tmp/tpl44-read.txt" } });
    const result = await dispatch(host, "tool_call", editEvent("/tmp/tpl44-read.txt"));
    if (!result.blocked) edits += 1;
    expect(edits).toBe(1);
    expect(result.blocked).toBeNull();
  });
});

describe("tpl44: bash lifecycle (classifier + permission levels)", () => {
  it("B1: a read-only command is allowed — the effect lands", async () => {
    fs.rmSync(CONFIG_PATH, { force: true });
    const host = makeHost();
    piGuardrailsExtension(host.pi);
    let shell = 0;

    const result = await dispatch(host, "tool_call", bashEvent("ls -la"));
    if (!result.blocked) shell += 1;
    expect(shell).toBe(1);
    expect(classifyCommand("ls -la").category).toBe("read_only");
  });

  it("B2: a catastrophic command with a failed typeback is refused before the effect", async () => {
    fs.rmSync(CONFIG_PATH, { force: true });
    fs.rmSync(VIOLATIONS, { force: true });
    const host = makeHost();
    piGuardrailsExtension(host.pi);
    let shell = 0;

    // The typeback prompt asks the operator to type the command exactly;
    // the fixture types the wrong text — the confirmation fails.
    const ctx = {
      hasUI: true,
      ui: {
        select: async () => "Allow once",
        input: async (_title: string, _placeholder?: string) => "wrong text",
        setStatus: (_id: string, _status: string) => {},
      },
    };
    const result = await dispatch(host, "tool_call", bashEvent("rm -rf /"), ctx);
    if (!result.blocked) shell += 1;
    expect(shell).toBe(0);
    expect(result.blocked?.reason).toContain("Catastrophic");
    expect(classifyCommand("rm -rf /").category).not.toBe("read_only");
  });

  it("B3b: a destructive-but-not-catastrophic command goes through the scope prompt", async () => {
    fs.rmSync(CONFIG_PATH, { force: true });
    const host = makeHost();
    piGuardrailsExtension(host.pi);
    let shell = 0;

    const result = await dispatch(host, "tool_call", bashEvent("rm -rf build/"), makeCtx("Allow once"));
    if (!result.blocked) shell += 1;
    expect(shell).toBe(1);
  });

  it("B3: an ask-level tool denies with the confirmation reason (the non-bash ask path)", async () => {
    writeConfig({ toolPermissions: { tools: { edit: "ask" } } });
    const host = makeHost();
    piGuardrailsExtension(host.pi);
    let edits = 0;
    await dispatch(host, "tool_result", { toolName: "read", input: { path: "/tmp/tpl44-ask.txt" } });

    const result = await dispatch(host, "tool_call", editEvent("/tmp/tpl44-ask.txt"), makeCtx("Allow once"));
    if (!result.blocked) edits += 1;
    // The production behavior: checkTool's ask level returns allowed=false +
    // needsConfirmation=true; the permission handler denies with the
    // confirmation reason (the interactive prompt path is the bash handler's
    // scope prompt). The decision precedes the effect.
    expect(edits).toBe(0);
    expect(result.blocked?.reason).toContain("confirmation");
  });

  it("B4: a blocked-level tool denies before the effect", async () => {
    writeConfig({ toolPermissions: { tools: { edit: "blocked" } } });
    const host = makeHost();
    piGuardrailsExtension(host.pi);
    let edits = 0;
    await dispatch(host, "tool_result", { toolName: "read", input: { path: "/tmp/tpl44-blocked.txt" } });

    const result = await dispatch(host, "tool_call", editEvent("/tmp/tpl44-blocked.txt"));
    if (!result.blocked) edits += 1;
    expect(edits).toBe(0);
    expect(result.blocked).not.toBeNull();
  });
});

describe("tpl44: classifier pass/block (direct)", () => {
  it("classifies the safe and unsafe commands", () => {
    expect(classifyCommand("ls -la").category).toBe("read_only");
    expect(classifyCommand("git status").category).toBe("read_only");
    const destructive = classifyCommand("rm -rf /");
    expect(destructive.category).not.toBe("read_only");
    expect(shouldBlock(destructive).block).toBe(true);
  });
});

describe("tpl44: output validation lifecycle (secret fixture)", () => {
  it("O1: detects the secret, logs it, and leaves the content unchanged (warning-only at this layer)", async () => {
    fs.rmSync(CONFIG_PATH, { force: true });
    fs.rmSync(VIOLATIONS, { force: true });
    const host = makeHost();
    piGuardrailsExtension(host.pi);

    const output =
      'AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE\nAWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY';
    const event = { toolName: "bash", output };
    const before = event.output;

    await dispatch(host, "tool_result", event);

    // The content comparison: the handler layer detects + logs; the returned
    // content is unchanged — warning-only enforcement at the Pi consumer
    // layer (the redaction enforcement lives at the Go content-filter layer).
    expect(event.output).toBe(before);
    const violations = readViolations();
    expect(violations.some((v) => v.law === "verify-before-commit")).toBe(true);
  });
});