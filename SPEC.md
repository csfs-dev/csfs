# Common Software Factory Spec (CSFS) — v0.1

**Status:** Draft. **License:** This document is licensed under [CC-BY-4.0](./LICENSE-docs). Schemas and conformance code are licensed under [Apache-2.0](./LICENSE).

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in [RFC 2119](https://www.ietf.org/rfc/rfc2119.txt).

---

## 1. Scope and terminology

CSFS defines a portable, version-controlled file format for a **software factory**: a system of AI agents that build software through named **stages**, under **gates** (human approval and deterministic checks), measured against **scenarios**, with every change backed by a signed **evidence record**.

CSFS is vendor-neutral. A conformant factory tree MUST run on any runtime that implements this spec, and MUST NOT require a reference that only one vendor's infrastructure can resolve (see §9, Portability). This document does not name, favor, or depend on any single implementation.

### 1.1 Terms

| Term | Meaning |
| --- | --- |
| Factory tree | A directory rooted at the file `software-factory.yaml`, holding every file this spec defines. |
| Agent | A configured AI actor that performs work: a model or harness, a prompt, and a scoped set of permissions. |
| Lead agent | The one agent, per factory, that receives incoming work and drives the pipeline. Exactly one agent MUST hold this role. |
| Pipeline | The stage graph that routes work from intake to completion. |
| Stage | One station in a pipeline: an agent does work, then control passes along an edge. |
| Approval gate | A pause point where a human decision is REQUIRED before a stage may proceed. |
| Check gate | A pause point where a command's exit status, not a human, decides whether a stage may proceed. |
| Scenario | An acceptance test whose pass/fail criteria are held back from the agent that is being evaluated against it. |
| Evidence record | A signed, structured statement describing one change: who and what approved it, what passed, and at what cost. |
| Trial | A reproducible replay of past work, used to compare agent or model configurations before adopting them. |

### 1.2 Relationship to prior art

CSFS's directory layout, inheritance model, and benchmark-pinning approach are substantially derived from the Open Factory Spec (OFS), published by Warp under the MIT License. See [NOTICE](./NOTICE) for the required attribution. CSFS renames OFS's concepts, restructures several of them, and adds gates, scenarios, evidence, and portability guarantees that OFS does not define. CSFS is not and does not claim to be backward-compatible with OFS; a full field-by-field correspondence is in [`docs/ofs-mapping.md`](./docs/ofs-mapping.md).

CSFS also reuses the open [Agent Skills](https://github.com/agentskills/agentskills) `SKILL.md` convention for packaging reusable procedures, unchanged.

---

## 2. Document model

### 2.1 Directory layout

```text
software-factory.yaml                           # required, exactly one, at the tree root
csfs-lock.yaml                                  # optional, runtime-written; resolved versions of every import
stages/<name>.md                                 # optional; stage prompt files referenced by the pipeline
agents/<name>/agent.md                           # agent definitions
agents/<name>/skills/**                          # optional; skills scoped to one agent
skills/**                                        # optional; skills shared by every agent
triggers/<name>/trigger.md                       # optional; event- or schedule-driven intake
environments/<name>.yaml                         # optional; execution sandboxes agents and evaluators run in
webhooks/<name>.yaml                             # optional; authenticated entry points for third-party event sources
evaluators/<slug>/evaluator.md                   # optional; LLM-as-judge run/stage/task graders
trials/<suite-slug>/suite.yaml                   # optional; reproducible comparison suite manifest
trials/<suite-slug>/cases/<case-slug>.yaml       # optional; one pinned comparison case
scenarios/<suite-slug>/suite.yaml                # optional; holdout acceptance-scenario suite manifest
scenarios/<suite-slug>/cases/<case-slug>.yaml    # optional; one holdout scenario, hidden from agents
evidence/**                                      # runtime-written evidence records; not authored by hand
```

All paths are relative to the tree root. Symlinks SHOULD NOT be followed when a runtime reads a factory tree.

A directory-derived name (`agents/<name>`, `triggers/<name>`, `environments/<name>`, `webhooks/<name>`) is that resource's identity. Renaming the resource means renaming its path. A field-derived name (`evaluators/<slug>`'s `name`, `trials/<suite-slug>`'s `name`, `scenarios/<suite-slug>`'s `name`) is that resource's display identity; `<slug>` is only a stable filesystem path.

### 2.2 File formats

- **YAML files** (`software-factory.yaml`, `environments/<name>.yaml`, `webhooks/<name>.yaml`, suite and case files) are UTF-8 YAML documents holding a single mapping. A runtime MUST reject a document with a duplicate mapping key.
- **Markdown-with-frontmatter files** (`agent.md`, `trigger.md`, `evaluator.md`) open with a `---` fence, hold a YAML mapping validated against that resource's schema, close with a matching `---` fence, and are followed by a Markdown body:
  - `agent.md`'s body is the agent's system prompt, unless the agent imports a shared agent (§4.4) and supplies only `additionalInstructions`.
  - `trigger.md`'s body is the prompt dispatched when the trigger fires.
  - `evaluator.md`'s body is the grading rubric, and MUST be non-empty.
- A runtime SHOULD normalize line endings (`CRLF`/`CR` to `LF`) before parsing.

### 2.3 Versioning and extensibility

- CSFS uses [Semantic Versioning](https://semver.org/) starting at `0.1`. Every factory tree using this revision MUST declare `csfsVersion: "0.1"` in `software-factory.yaml`. A runtime MUST select the schema matching the declared version and MUST reject a tree declaring a version it does not implement.
- **Strict core, open extensions.** Every core schema object rejects unknown keys (`additionalProperties: false`) except keys matching `^x-`. A runtime MUST preserve `x-` keys it does not understand and MUST NOT reject a document for their presence. This is how a vendor adds platform-specific configuration without forking the spec, and §9 makes it a portability requirement rather than an optional courtesy.

### 2.4 Environments

**Path:** `environments/<name>.yaml`. **Schema:** `schema/csfs-0.1.schema.json#/$defs/environment`.

An environment names the sandbox an agent, trigger, or evaluator runs in: its operating system, CPU architecture, compute size, boot image, and setup commands.

- `platform.os` defaults to `linux` when `platform` is left out entirely, or given without an `os` key.
- An environment whose `platform.os` is `linux`, or that omits `platform` altogether, MUST declare `platform.linux.image` and MUST NOT also declare `platform.mac`.
- An environment whose `platform.os` is `macos` MUST NOT declare `platform.linux`.
- An environment whose `platform.os` is `windows` MUST NOT declare `platform.linux` or `platform.mac`.

### 2.5 Webhooks

**Path:** `webhooks/<name>.yaml`. **Schema:** `schema/csfs-0.1.schema.json#/$defs/webhook`.

A webhook registers a third-party event source so a trigger can act on an authenticated inbound delivery.

- `secretName` is REQUIRED and names a runtime-managed secret; the signing secret or bearer token value itself MUST NOT appear in the file.
- `signatureScheme` is REQUIRED when `authMode` is `signature`, and MUST NOT be set for any other `authMode`.
- `deliveryIdHeader`, when set, MUST be a syntactically valid HTTP header name, and MUST NOT name a header that carries credentials on the request, such as `Authorization` or `Cookie`. A webhook definition exists to authenticate the sender; letting it also echo a credential-bearing header back out defeats that purpose.

---

## 3. Agents

**Path:** `agents/<name>/agent.md`. **Schema:** `schema/csfs-0.1.schema.json#/$defs/agent`.

An agent's frontmatter configures its model or harness, its environment, and its permissions; the Markdown body is its prompt.

- A factory MUST have at least one effective agent and exactly one effective agent with `role: lead`, after resolving any imported agents (§4.4). A local agent not based on an import MUST declare `role: lead` if it is meant to fill that role; omitting `role` defaults to `custom`.
- `spawnableBy` controls which sibling agents may spawn this agent as a child run. Omitted means only the lead agent may spawn it; `[]` means no sibling may; a non-empty list is an exact allowlist. `spawnableBy` MUST NOT be set when `software-factory.yaml` declares a `pipeline`, because the pipeline graph determines every spawning relationship.
- Exactly one of `model` or `harness` MUST be set at `agentDefaults`; an agent or trigger MAY omit both to inherit, or set exactly one to override.
- If `environment` is set, a matching `environments/<name>.yaml` MUST exist.

### 3.1 Inheritance

Execution settings cascade along two independent chains:

1. **Agents and triggers:** `software-factory.yaml` (`agentDefaults`) → `agents/<name>/agent.md` → `triggers/<name>/trigger.md`.
2. **Evaluators:** `software-factory.yaml` (`evaluatorDefaults`) → `evaluators/<slug>/evaluator.md`. Evaluators do NOT inherit `model` from `agentDefaults`.

How an unset or `null` field behaves:

- Leaving a field out entirely takes whatever value the level above it has.
- Writing `null` on `model`, `environment`, `networkPolicy`, or `harness.type` behaves the same as leaving it out: the parent's value still applies.
- Writing `null` on `harness.reasoningLevel` or `harness.auth` does the opposite: it wipes whatever the parent set, rather than carrying it forward, so a lower level starts from nothing instead of inheriting.
- For list- or map-shaped fields (`secrets`, `mcpServers`), writing a value at a lower level throws away the inherited one rather than combining with it; writing an explicit empty `[]` or `{}` is how a lower level clears an inherited value without supplying a replacement.
- **Policy hooks** (`policyHooks`): see §3.3.
- **`model` vs. `harness`:** mutually exclusive wherever both appear. `model: <id>` is shorthand for the runtime's default harness at that model.

### 3.2 Skills

Skills follow the open `SKILL.md` convention unchanged. An agent sees skills from `agents/<name>/skills/**` and `skills/**`; an agent-scoped skill takes precedence over a factory-wide skill with the same name.

### 3.3 Policy hooks

`policyHooks` is an optional ordered list, settable at `software-factory.yaml`, `agentDefaults`, or an agent, of external policy sources a runtime consults before letting an agent take an action (for example, an editor-format permission hook). This is distinct from the check gates defined in §5.2, which gate a stage transition, not an individual action.

- Setting the list on an agent overrides `agentDefaults.policyHooks` outright, down to an empty list if that's what is written; leaving it unset keeps the default. Whatever list an agent ends up with, a runtime MUST still run the factory-wide sources afterward, in the order they were written, and an agent has no way to opt out of them.
- Each hook source names a `format` (a profile a runtime documents support for), a `path`, an optional `repository` it is read from, `strict` (fail the run if the source cannot load or a loaded hook errors; default `false`), and `onAsk` (what happens when a hook asks for approval but nobody can answer: `deny` lets the run continue past the action, `fail_run` ends the run; default `deny`).
- A runtime that cannot enforce a declared hook format MUST reject the run before the affected agent executes. Schema validity alone does not establish runtime support.

### 3.4 Imported agents

A local `agents/<name>/agent.md` MAY declare `import` to reuse a shared agent definition without copying it (§4.4 and §9 govern where that shared definition may live). The local name stays the one derived from the file path. Resolve the imported base first, then apply local frontmatter; local fields replace the corresponding imported fields, except `harness`, which merges field-by-field. The imported agent supplies the prompt; local `params` fill parameters it declares, and a non-empty local body fills its `additionalInstructions` slot if it exposes one.

---

## 4. Pipeline

**Path:** `software-factory.yaml` → `pipeline`. **Schema:** `schema/csfs-0.1.schema.json#/$defs/pipeline`.

A `pipeline` is an explicit multi-stage graph driven by agents. It MAY be declared inline, or resolved from an imported pipeline (§4.4).

### 4.1 Stages and edges

- The effective root scope's `agent` MUST resolve to the lead agent.
- A stage is a **leaf** (declares `prompt`, as inline text or `{file: "<path>"}` relative to the tree root), a **compound stage** (declares its own nested `start` and `stages`), or an **imported scope** (declares `import` and an outgoing `to`).
- Stage names are globally unique across the whole pipeline, non-empty, contain no `/`, and are not `start`, `end`, or `lead`.
- When a stage's `agent` equals the enclosing scope's agent, the stage runs inline in that agent's session. When it differs, the enclosing agent instead starts it as a separate child run: it hands the child whatever `inputs` names from the surrounding context, and reads back whatever `outputs` the child reports once it finishes.
- `agentFrom: { fact: <name>, map: { <value>: <agent> } }` MAY replace `agent` on a **leaf** stage only, to pick the executing agent from a fact the run carries (for example, routing by ticket domain to the agent that owns it); a compound stage MUST use `agent`, never `agentFrom`, since there is no single piece of work at that level for a fact-based choice to apply to. (An imported scope sets neither: see §4.4.) A fact value absent from `map` MUST block the run with that reason; a runtime MUST NOT fall back to another agent.
- No agent may contain, directly or through another nested scope, a scope that it is itself staffed inside — that would have it wait on a run of its own that has not finished. For the same reason, the factory's lead agent belongs only at the pipeline's root and MUST NOT be staffed inside a scope nested under some other stage.
- `start.to` may only name a sibling stage within the same scope; it MUST NOT resolve to `end` — a scope has to carry out at least one stage before it is allowed to close. A stage's own `to`, by contrast, may target a sibling stage or `end` itself, and landing on `end` is what closes that scope out. Every scope's graph MUST offer at least one route from `start` to `end`. A stage nothing points to is still allowed to exist; a stage-targeted trigger or trial MAY enter it directly without going through an edge.

### 4.2 Edges

An edge in `to` is one of:

- A bare string: an unconditional transition to that sibling stage (or `end`).
- An object `{ stage, when? }`: taken when `when` (a natural-language condition the enclosing agent evaluates) holds, or unconditionally if `when` is omitted. A list of such objects is evaluated in order after the stage finishes.
- An object `{ stages: [<name>, ...] }`: a fan-out edge. Every named stage starts; the run then stands in all of them at once.
- An object `{ stage, join: [<name>, ...] }`: taken exactly once, when every stage named in `join` has ended. This is how a fan-out (above) is closed back to a single stage.
- An object `{ stage, on: { source, event, filter? }, when? }`: an **external-event edge**. It is not tried when the stage ends. It is tried when a matching external event arrives for the run's work item while the run stands in that stage. `source` and `event` use the same vocabulary as a trigger (§6). `when`, if present, still applies at the moment the event arrives.

A runtime MUST reject a pipeline where `join` lists a stage not reachable from a preceding fan-out that named it, and MUST reject a cycle among fan-out/join pairs.

### 4.3 Gates

A stage MAY declare `approvals` (§5.1) and `checks` (§5.2), each an ordered map of gate name to gate definition, and MAY declare `holdout` (§8.1) binding the stage to a scenario suite. All gate kinds for a stage are evaluated in declaration order: approvals, then checks, then the holdout threshold, before any `to` edge is tried.

### 4.4 Imported pipelines

- At `pipeline.import`, the imported pipeline supplies the entire root graph; `agent`, `start`, and `stages` MUST NOT also be set at that root.
- An imported-scope stage sets `import` and its own `to`; the import supplies the scope's agent, entry transitions, and child stages. `agent`, `prompt`, `start`, and `stages` MUST NOT be set on that wrapper stage.
- The expanded graph MUST satisfy every rule in §4.1–4.2. A name collision between an import's stages and the importing pipeline's own stages is an error. Cyclic import chains MUST be rejected.
- Four fields customize an import without redefining its transitions or prompts: `params.<stage>.<parameter>` fills a parameter an imported leaf prompt declares; `staffing.<stage>` (and `staffing.lead` for the imported scope's own root agent) reassigns which agent runs an imported stage; `agents.<imported-agent-name>` swaps a shared agent used throughout the import for a local one that extends that same component; and `gateOverrides.<stage>.<gate>` patches one gate's fields, or removes it with `null`. See `docs/ofs-mapping.md` for the OFS field each one corresponds to.

### 4.5 Closing a run from outside

`pipeline.closesOn` is an optional list of `{ on: { source, event, filter? }, from?: [<stage>, ...], when? }`. When a matching event arrives for a run's work item while the run stands in a stage named in `from` (default: every stage), the run moves to `end`. This differs from an external-event edge (§4.2) in that it applies factory-wide rather than from one stage, and always terminates rather than routing onward.

---

## 5. Gates

### 5.1 Approval gates

**Schema:** `schema/csfs-0.1.schema.json#/$defs/approvalGate`.

An approval gate is a human-in-the-loop pause point:

```yaml
approvals:
  design_signoff:
    kind: design
    when: The change touches a public API contract.
    prompt: Review the design and confirm it is safe to build.
    outputs: "'approved' to proceed, or 'revise' with requested changes."
    requiredApprovers: 1
```

- `kind` MUST be one of `spec`, `design`, `diff`, or `custom`, naming what artifact the human is reviewing.
- `when` is optional; omitted, the gate always opens once the stage's work completes.
- `prompt` tells the reviewer what to look at and what decision is needed; `outputs` is the expected response vocabulary, which a `to` edge's `when` MAY reference.
- `requiredApprovers` (default `1`) is the number of distinct human approvers REQUIRED before the gate opens.
- A runtime MUST record, for every approval gate it opens, the identity of each approver, their decision, and the time of decision, and MUST include that record in the evidence record for the change (§7). An approval gate with no recorded approver identity produces no valid evidence.

### 5.2 Check gates

**Schema:** `schema/csfs-0.1.schema.json#/$defs/checkGate`.

A check gate is a deterministic pause point decided by a command's exit status, run in the stage's environment:

```yaml
checks:
  typecheck:
    command: npm run typecheck
    workingDirectory: packages/web
    timeoutSeconds: 600
    retries:
      max: 2
      backoffSeconds: 30
    onFailure: block
```

- `command` is a shell command or an argv array. Exit code `0` means the check passes; any other exit code means it fails.
- `retries.max` (default `0`) is the number of additional attempts after a failure, each after `retries.backoffSeconds` (default `0`). A runtime MUST record every attempt (command, exit code, duration) for the evidence record.
- `onFailure` is `block` (default; the stage does not advance until the check passes or retries are exhausted, at which point the run halts for human intervention) or `warn` (the stage advances regardless, and the failure is recorded).
- `timeoutSeconds`, if set, bounds one attempt; a timed-out attempt counts as a failure.

### 5.3 Ordering and unsupported capability

A runtime that cannot execute a declared check gate's command, or cannot enforce a declared approval requirement, MUST reject the run before the affected stage executes rather than silently skip the gate. Gate evaluation order within a stage is fixed by §4.3.

---

## 6. Triggers

**Path:** `triggers/<name>/trigger.md`. **Schema:** `schema/csfs-0.1.schema.json#/$defs/trigger`.

A trigger connects a factory to an external event or schedule source and carries the prompt dispatched when it fires.

- A trigger MUST declare at least one entry in `on`, each `{ source, event, filter? }`. `source` and `event` identifiers (for example `source: code-host`, `event: pull_request_opened`) are runtime-defined; this spec fixes only their shape, not their vocabulary, since that vocabulary differs by integrated system.
- A trigger targets either `agent` (default: the lead agent) or a pipeline `stage`, never both. Targeting `stage` requires a `pipeline` in `software-factory.yaml`, MUST reference an existing stage, and MUST NOT set per-run overrides (`model`, `harness`, `environment`, `secrets`, `mcpServers`, `requiredRepos`).
- A scheduled entry (`source: schedule`, `event: cron_fired`) MUST declare `schedule.cron` (a five-field UTC cron expression or standard descriptor). A non-scheduled entry MUST NOT declare `schedule`.
- Filter predicates combine with logical AND; an absent key is a wildcard.

---

## 7. Evidence

**Schema:** `schema/evidence-0.1.schema.json`.

Every change a factory proposes MUST be backed by an evidence record. A record is a [DSSE envelope](https://github.com/secure-systems-lab/dsse) carrying a signed [in-toto Attestation Statement (v1)](https://github.com/in-toto/attestation/blob/main/spec/v1/statement.md): `payloadType` identifies the enclosed payload as an in-toto statement, `payload` is that statement encoded as base64, and `signatures` holds one or more `{keyid, sig}` pairs computed over the payload. A runtime MUST reject an evidence record whose `signatures` list is empty; this spec does not mandate a signing algorithm, key format, or trust root (that is a runtime and deployment decision), but an unsigned statement does not qualify as an evidence record.

Once decoded, the statement's `subject` names the commit or pull request the record is about, by content digest. Its `predicateType` is `https://csfs.dev/evidence/v0.1` (this host is a placeholder pending a maintained home for the spec; a runtime MUST treat the URI as an opaque identifier, not a location it dereferences).

The predicate records, at minimum:

- `factory`: the factory's `name` and `csfsVersion`.
- `run`: a run identifier and start/end timestamps.
- `agent`: the agent's name, role, and resolved model (and harness, if set).
- `specRef`: a path or link to the spec or ticket the change implements, if any.
- `stage`: the pipeline stage the change was produced in.
- `approvals`: one entry per approval gate opened, with its `kind` and, for every approver who acted, that approver's own identity, their own decision, and when they decided (§5.1) — not a single decision standing in for the whole gate, since `requiredApprovers` can call for more than one person to weigh in.
- `checks`: one entry per check gate run, each carrying every attempt made (its command, exit code, and duration), not only the final one, alongside the gate's overall outcome (§5.2).
- `scenarios`: present whenever a `holdout` suite was bound to the stage (§8.1): the satisfaction score and the list of failed scenario identifiers (never the scenario content itself).
- `cost`: REQUIRED, and MUST report at least `inputTokens`, `outputTokens`, and `retries` — use `0` where a figure genuinely does not apply; what the schema forbids is leaving the field out, not a zero value in it.
- `changeRefs`: REQUIRED, and MUST name at least the commit and the repository the change targets; `pullRequest` joins the record once a pull request exists.

A runtime MUST NOT omit a gate or scenario suite that applied to the stage from the record, even to report a failure, and MUST NOT emit a record with an empty `cost` or `changeRefs` object. An evidence record is append-only once written; a correction MUST be a new, separately signed record whose `supersedes` names the one it corrects, never an edit to the original.

---

## 8. Scenarios and trials

### 8.1 Holdout scenarios

**Paths:** `scenarios/<suite-slug>/suite.yaml`, `scenarios/<suite-slug>/cases/<case-slug>.yaml`.

A holdout scenario is an acceptance test whose pass/fail criteria are withheld from the agent under evaluation, so the agent cannot build to the test instead of the requirement.

- A suite manifest declares a unique `name`, a `minSatisfaction` in `[0, 1]`, and an ordered `cases` list of slugs, each with a matching `cases/<case-slug>.yaml` file.
- A case file declares `title`, `acceptance` (the hidden criteria text), and an optional `command` a runtime MAY use to grade it deterministically; both are withheld from the implementing agent's context.
- A stage binds to a suite with `holdout: { suite: <suite-name>, minSatisfaction?: <number> }` (defaulting to the suite's own `minSatisfaction` if omitted). A runtime grades every case, computes `satisfaction = passedCases / totalCases`, and the stage's gates (§5) treat `satisfaction < minSatisfaction` as a blocking failure.
- A runtime MUST show the implementing agent only which case identifiers failed, never a case's `title`, `acceptance`, or `command`. Revealing holdout content to the agent under evaluation voids the suite's holdout property for that run and a runtime SHOULD record the exposure in the evidence record.

### 8.2 Trials

**Paths:** `trials/<suite-slug>/suite.yaml`, `trials/<suite-slug>/cases/<case-slug>.yaml`.

A trial replays past work to compare agent or model configurations before adopting a change to the factory, mirroring OFS's benchmarks:

- A suite manifest targets exactly one of `agent`, `stage` (requires a pipeline), or `scopeMode: task` (the whole logical task tree), and MAY declare `configurations`: named sets of per-agent `model`/`harness` overrides compared across the same case set.
- A case file declares `title`, `prompt`, `successCriteria`, and `startingRepoRefs` pinned to exact 40-character commit SHAs, so a trial is reproducible as the codebase moves on.
- `agentDefaults.validatedBy: { trial: <suite-slug>, runId, at, result }` is an OPTIONAL record of which trial run most recently validated the current configuration. A runtime SHOULD treat the configuration as unvalidated, and SHOULD surface that state rather than silently trust it, whenever the agent's model, harness, skills, or stage prompts differ from what that run used.

---

## 9. References and portability

CSFS exists because a spec that only resolves inside one vendor's infrastructure is not actually portable, whatever its license says. This section is binding, not aspirational.

- Any reference this spec defines — an imported agent or pipeline (§3.4, §4.4), an environment image, an `mcpServers` URL, a secret name — MUST be resolvable using only infrastructure the customer controls: a Git remote the customer can reach, a container registry the customer can pull from, a secret store the customer already operates. A runtime MAY offer a hosted registry of importable components as a convenience, but MUST NOT make resolving a reference *require* reaching that runtime vendor's own service, and MUST document a self-hosted or customer-hosted resolution path for every reference kind it supports.
- A `source` on an `import` is a URI-like string a runtime resolves; this spec does not reserve any vendor's namespace within it (contrast OFS's `warp/<name>@<selector>`, which only resolves inside Warp's own hosting). A conformant runtime's documentation MUST say which `source` schemes it accepts and how each is resolved.
- Extension keys (`^x-`, §2.3) MUST be accepted by every conformant runtime, even one that does not understand a given key's content. A runtime MUST NOT set `additionalProperties: false` in a way that rejects an otherwise-unknown `x-` key; doing so is non-conformant regardless of what the runtime's own private dialect requires internally.
- A runtime MUST report an error if it cannot resolve a reference; it MUST NOT silently omit the referenced component from the expanded factory.

---

## 10. Extensions

A runtime or tool extending CSFS SHOULD place its configuration under a namespaced `x-` key (for example `x-acme: { ... }`) rather than petitioning for a new unprefixed top-level key. An extension key:

- MUST NOT be required for a factory tree to satisfy this spec's normative rules;
- MUST be ignorable by a conformant runtime that does not implement it, without that runtime producing an incorrect result for the rest of the document;
- SHOULD be documented by the runtime that defines it, including its shape and what happens when it is absent.

---

## 11. Versioning

- `csfsVersion` follows SemVer. Within `0.x`, a minor-version bump MAY add optional fields and MUST NOT change the meaning of an existing required field. A runtime MUST refuse a tree declaring a `csfsVersion` it does not implement, rather than guess at a best-effort mapping.
- A breaking change to a required field or to execution semantics requires a new minor version (pre-1.0) or major version (post-1.0), and the superseded version's schema MUST remain published and resolvable at a stable, versioned path for existing trees to keep validating against.

---

## 12. Conformance

An implementation claims conformance to CSFS v0.1 at one of two levels:

- **Validator conformance:** the implementation correctly accepts every valid factory tree and rejects every tree violating a MUST rule in this document, including inherited and imported configurations, judged against the schemas in `schema/` and the cross-file rules this document states that JSON Schema alone cannot express.
- **Runtime conformance:** validator conformance, plus correct execution of the pipeline, gate, scenario, and evidence semantics in §4–§8, including recording approver identity, holdout non-disclosure, and append-only evidence.

A runtime MAY implement a subset of resource kinds (for example, no `environments/`, running every agent in one fixed sandbox) and still claim runtime conformance for the kinds it implements, provided it rejects, rather than silently ignores, a factory tree that uses a kind it does not implement.

This repository's `conformance/validate.mjs` performs validator-conformance checks against the fixtures in `conformance/valid/` and `conformance/invalid/` and against `examples/`.

---

## 13. Security considerations

- **Secrets never live in a factory tree.** `secrets` fields carry names only; values come from a runtime-managed store. A tree containing what looks like a live credential is a defect in the tree, not a feature a runtime should accommodate.
- **Approval gates are a control, not a formality.** A runtime MUST NOT let an agent satisfy its own approval gate (an agent approving its own diff, for example by forging the approver identity it records). Approver identity SHOULD come from the same authentication system that gates write access to the repository the change targets.
- **Check gates run untrusted-adjacent commands.** A check gate's `command` runs in the stage's environment with that environment's network and filesystem access; a runtime SHOULD apply the same sandboxing and `networkPolicy` to a check gate's command as it does to the agent's own actions, since a check gate is a natural place to smuggle an exfiltration step if the environment is not isolated per run.
- **Holdout content is a secret, scoped to one audience.** A runtime MUST isolate holdout scenario content (§8.1) from the agent under evaluation with the same rigor as a credential: not just omitted from the prompt, but inaccessible to any tool call the agent can make (file reads, shell access, MCP tools) within that run's sandbox.
- **Evidence records are an audit trail, not a secret.** They SHOULD NOT embed secret values, full source diffs, or personal data beyond the approver identity §5.1 requires; link to the commit or pull request instead of inlining it.
- **Imports are supply chain.** An `import` (§3.4, §4.4) that resolves to a mutable reference (a branch, a floating tag) is a standing risk; a runtime SHOULD warn, and a factory author SHOULD prefer, a pinned version selector or commit.

---

## 14. Roadmap (not in v0.1)

The following were raised against OFS by external contributors and are judged out of scope for a v0.1 draft, either because they need more design work than a first release should carry, or because CSFS's existing primitives already cover the load-bearing part of the need:

- **A full access-control resource model** (separate `credentials`, `tools`, `capabilities`, and work-queue `lanes` resources, as proposed against OFS to decouple an agent's permissions from its role and to prioritize queued work). CSFS v0.1 keeps permissions on the agent itself (`secrets`, `mcpServers`, `policyHooks`, `networkPolicy`) and does not define a queueing or lane model. A future version may split these out if v0.1's agent-scoped model proves too coarse in practice.
- **Versioned, scoped skill registry references** beyond the generic `import` mechanism in §3.4/§4.4. v0.1's `import` already lets a skill-like component be referenced and pinned; a dedicated skill-registry convention with its own selector syntax is deferred until there is a candidate registry to design against.
- **Deep configuration-staleness tracking.** §8.2's `validatedBy` records the last trial that validated a configuration; a fuller model (automatically invalidating that record when any contributing input changes, and letting a runtime choose to warn, gate, or block on staleness) is deferred pending implementation experience.
- **Self-improvement loops** that let evaluator or trial output automatically propose changes to agent prompts or pipeline structure are out of scope for v0.1, which treats the factory tree as something a human edits.
