# OFS → CSFS mapping

This table maps every concept and field in the Open Factory Spec (OFS) v0.2.0 — `SPEC.md`, the nine schema files under `schemas/`, and the nine issues filed against the public repository (#2, #3, #4, #7–#11) — to its CSFS v0.1 equivalent, or records why CSFS does not adopt it. OFS is licensed MIT by Warp; see [`NOTICE`](../NOTICE).

Legend: **Renamed** — same concept, different name/shape in CSFS. **Restructured** — concept kept, mechanism differs materially. **Added** — CSFS-only, not in OFS. **Not adopted** — deliberately left out, with reason. **Roadmap** — deferred past v0.1; see `SPEC.md` §14.

This file is meant to list every leaf field reachable from OFS's nine schema files (`common.schema.json`, `factory.schema.json`, `worker.schema.json`, `automation.schema.json`, `runner.schema.json`, `webhook.schema.json`, `scorer.schema.json`, `benchmark-suite.schema.json`, `benchmark-task.schema.json`), not just the objects that hold them, so a table row is per-field wherever a field's own mapping or non-adoption isn't obvious from its parent row. One exception: `common.schema.json`'s pure validation primitives — `nonEmptyString`, `nullableNonEmptyString`, `clearableString`, `optionalText`, `codeForge`, `secretName`, `workerRole`, `taskScopeMode`, and `scorer.schema.json`'s `unitInterval` — are string/number constraints reused across many fields, not fields themselves, so they get this one blanket note instead of a row each: CSFS keeps an equivalent constraint everywhere the field they constrain is kept.

## Naming rationale

CSFS renames OFS's vocabulary for three reasons. First, an open spec should not carry one vendor's product vocabulary. Second, each name should be a term software teams already use for the same idea. Third, no name should collide with an established meaning elsewhere in a typical toolchain. Renaming does not remove the MIT attribution obligation; see [`NOTICE`](../NOTICE). Because the names differ, CSFS is not backward-compatible with OFS; the last section of this file outlines an importer. Every name below has applied since CSFS v0.1, the first draft.

| OFS name | CSFS name | Why |
| --- | --- | --- |
| `factory.yaml` | `software-factory.yaml` | Names the root file after the spec, so the filename alone says what the file is. "Factory" on its own already means something else in many codebases (test-data and model factories, for example a Laravel project's `database/factories/`). Distinct root filenames also let an OFS tree and a CSFS tree sit in one repository during a migration. |
| `schemaVersion` | `csfsVersion` | Says which spec the version belongs to, so a validator can tell a CSFS file from an OFS file, or from any other YAML that carries a schema version, without guessing. The value restarts at `"0.1"` because CSFS keeps its own version line (`SPEC.md` §11). |
| `worker` (`workers/`, `worker.md`, `workerDefaults`, `configurations[].workers[]`) | `agent` (`agents/`, `agent.md`, `agentDefaults`, `configurations[].agents[]`) | "Agent" is the common term for a configured AI actor (a model or harness, a prompt, and permissions), as in `AGENTS.md`. "Worker" already names queue consumers and background processes in most application frameworks. |
| `workerRole` | `role` | The field sits on an agent, so the prefix repeats what the context already says. |
| `foreman` (role value, reserved stage name, `staffing.foreman`) | `lead` (`role: lead`, reserved stage name, `staffing.lead`) | "Lead" is the usual software term for whoever takes incoming work and coordinates others, as in "tech lead". "Foreman" leans on the factory metaphor and carries a gendered suffix. |
| `blueprint` | `pipeline` | The object is a stage graph that work moves through at run time. CI/CD users already call that a pipeline, while "blueprint" suggests a static design document. |
| `runner` (`runners/`) | `environment` (`environments/`) | The file describes a sandbox: OS, CPU architecture, compute size, image, and setup commands. It is not the process that executes jobs, which is what "runner" means in GitHub Actions and GitLab CI. |
| `linux.dockerImage` | `linux.image` | Avoids implying a specific container runtime. |
| `scorer` (`scorers/`, `scorer.md`, `scorerDefaults`) | `evaluator` (`evaluators/`, `evaluator.md`, `evaluatorDefaults`) | "Evaluator" and "evals" are the established terms for LLM-as-judge grading against a rubric. |
| `benchmark` (`benchmarks/`) | `trial` (`trials/`) | These suites are internal, commit-pinned replays used to compare configurations before adopting one, not public leaderboards, which "benchmark" tends to suggest. A separate word also keeps trials apart from CSFS's holdout `scenarios` (§8.1): a trial's success criteria are visible to the configuration under test, a scenario's are withheld from it. |
| `tasks` (in a suite) | `cases` | `scopeMode: task` already uses "task" for the whole logical task tree; "case" keeps one meaning per word inside a suite. |
| `automations/<name>/automation.md` | `triggers/<name>/trigger.md` | The resource declares what starts a run (an event or a schedule) and which agent or stage handles it, so the name says that directly. The event list inside the file moved from `triggers[]` to `on[]`, so the word "trigger" names only the resource. |
| `provider` (in a trigger entry) | `source` | The same `{source, event, filter}` shape is reused for edge-level `on` and for `closesOn` (§4), where the origin can be a code host, a chat tool, or a scheduler. "Source" covers all of them; "provider" reads as a cloud or model provider. |
| `codeForge`, `codeForges` | `codeHost`, `codeHosts` | "Code host" is the more widely understood term for GitHub, GitLab, Bitbucket, and similar services. |
| `cloudProviders` | `cloudIdentities` | The block holds only identity-federation settings (an AWS role ARN, a GCP service account and workload identity pool), not provider configuration in general. The name says what it carries. |
| `hooks`, `hookSource` | `policyHooks`, `policyHookSource` | CSFS adds check gates (§5.2), which also run external logic. The prefix separates the two: a policy hook decides whether an agent may take one action, and a check gate decides whether a stage may hand off. It also avoids confusion with git hooks and with `webhooks/`, which is its own resource in both specs. |
| `extends: warp/...@<selector>` | `import: { source, version }` | More than a rename. The OFS form resolves only inside one vendor's hosting, while `import` names a source that MUST be resolvable using only infrastructure the customer controls (§9). "Import" also reads as pulling in a shared component, not class-style inheritance. |
| `gates` | `approvals` + `checks` | More than a rename. OFS gates are human-only. CSFS adds deterministic gates decided by a command's exit status, so the two kinds get separate names and separate fields (§5.1, §5.2). |

## Cross-cutting sub-fields

These fields sit inside objects whose parent row elsewhere in this file already names them in aggregate (`cloudProviders`, `harness.auth`, `mcpServers` entries, `hooks` entries, `requiredRepos` entries, `runner.platform`); this table exists so none of their own sub-fields is left unmapped.

| OFS field | CSFS field | Status |
| --- | --- | --- |
| `cloudProviders.aws.roleArn` | `cloudIdentities.aws.roleArn` | Renamed (container only) |
| `cloudProviders.gcp.projectNumber` | `cloudIdentities.gcp.projectNumber` | Renamed (container only) |
| `cloudProviders.gcp.serviceAccountEmail` | `cloudIdentities.gcp.serviceAccountEmail` | Renamed (container only) |
| `cloudProviders.gcp.workloadIdentityFederationPoolId` | `cloudIdentities.gcp.workloadIdentityFederationPoolId` | Renamed (container only) |
| `cloudProviders.gcp.workloadIdentityFederationProviderId` | `cloudIdentities.gcp.workloadIdentityFederationProviderId` | Renamed (container only) |
| `harness.auth.source` (`secret`\|`environment`) | `harness.auth.source` | Unchanged |
| `harness.auth.secretName` (required when `source: secret`) | `harness.auth.secretName` | Unchanged |
| `harness.type` | `harness.type` | Unchanged |
| `harness.model` | `harness.model` | Unchanged |
| `harness.reasoningLevel` (clears, rather than inherits, on explicit `null`) | `harness.reasoningLevel`, same clear-on-`null` rule (`SPEC.md` §3.1) | Unchanged |
| `networkPolicy.allowedHosts` | `networkPolicy.allowedHosts` | Unchanged |
| `networkPolicy.deniedHosts` | `networkPolicy.deniedHosts` | Unchanged |
| `mcpServerEntry.command` | `mcpServers.<name>.command` | Unchanged |
| `mcpServerEntry.args` | `mcpServers.<name>.args` | Unchanged |
| `mcpServerEntry.env` | `mcpServers.<name>.env` | Unchanged |
| `mcpServerEntry.url` | `mcpServers.<name>.url` | Unchanged |
| `mcpServerEntry.headers` | `mcpServers.<name>.headers` | Unchanged |
| `mcpServerEntry` `command`/`url` mutual exclusion | Same | Unchanged |
| `hookSource.format` | `policyHookSource.format` | Renamed (container only) |
| `hookSource.path` | `policyHookSource.path` | Renamed (container only) |
| `hookSource.repository` | `policyHookSource.repository` | Renamed (container only) |
| `hookSource.strict` | `policyHookSource.strict` | Renamed (container only) |
| `hookSource.onAsk` (`deny`\|`fail_run`) | `policyHookSource.onAsk` | Renamed (container only) |
| `hookSource.allowDeferred` | `policyHookSource.allowDeferred` | Renamed (container only) |
| `requiredRepos[].codeForge` | `requiredRepos[].codeHost` | Renamed |
| `requiredRepos[].owner` | `requiredRepos[].owner` | Unchanged |
| `requiredRepos[].name` | `requiredRepos[].name` | Unchanged |
| `runner.platform.os` (`linux`\|`macos`\|`windows`, default `linux`) | `environment.platform.os` | Unchanged |
| `runner.platform.arch` | `environment.platform.arch` | Unchanged |
| `runner.platform.linux.dockerImage` | `environment.platform.linux.image` | Renamed — see the Runners table below |
| `runner.platform.linux.registryCredentialSecretName` | `environment.platform.linux.registryCredentialSecretName` | Unchanged |
| `runner.platform.mac.version` | `environment.platform.mac.version` | Unchanged |
| OFS's `declaresLinuxOrDefault`/`declaresMacOS`/`declaresWindows` mutual-exclusion `$defs` | `SPEC.md` §2.4's Linux/macOS/Windows rules, enforced by `allOf`/`if`/`then` in `schema/csfs-0.1.schema.json#/$defs/environment` | Unchanged mechanism, own wording and `$defs` names |

## Directory layout and document model

| OFS | CSFS | Status |
| --- | --- | --- |
| `factory.yaml` | `software-factory.yaml` | Renamed |
| `schemaVersion: "0.2.0"` | `csfsVersion: "0.1"` | Renamed |
| `stages/<name>.md` | `stages/<name>.md` | Unchanged |
| `workers/<name>/worker.md` | `agents/<name>/agent.md` | Renamed |
| `workers/<name>/skills/**` | `agents/<name>/skills/**` | Renamed |
| `skills/**` (factory-wide) | `skills/**` | Unchanged |
| `automations/<name>/automation.md` | `triggers/<name>/trigger.md` | Renamed |
| `runners/<name>.yaml` | `environments/<name>.yaml` | Renamed |
| `webhooks/<name>.yaml` | `webhooks/<name>.yaml` | Unchanged |
| `scorers/<slug>/scorer.md` | `evaluators/<slug>/evaluator.md` | Renamed |
| `benchmarks/<suite>/suite.yaml` + `tasks/<task>.yaml` | `trials/<suite>/suite.yaml` + `cases/<case>.yaml` | Renamed |
| (none) | `scenarios/<suite>/suite.yaml` + `cases/<case>.yaml` | Added — holdout acceptance scenarios, §8.1 |
| (none) | `evidence/**` (runtime-written) | Added — §7 |
| Path-derived identity (worker/automation/runner/webhook) | Same rule, renamed resources | Unchanged |
| Field-derived identity with stable slug (scorer/benchmark suite) | Same rule, renamed resources (`name` + `<slug>`) | Unchanged |
| YAML duplicate-key rejection | Same | Unchanged |
| Markdown-with-frontmatter format (`worker.md`, `automation.md`, `scorer.md`) | Same format (`agent.md`, `trigger.md`, `evaluator.md`) | Unchanged |
| `additionalProperties: false` + `patternProperties: "^x-"` | Same convention | Unchanged, and made a portability MUST (`SPEC.md` §9), not just a SHOULD |

## Versioning

| OFS | CSFS | Status |
| --- | --- | --- |
| SemVer `schemaVersion`, strict version match | SemVer `csfsVersion`, strict version match | Unchanged |
| v0.1 → v0.2.0 broke compatibility with no deprecation window | `SPEC.md` §11 requires superseded schemas stay published at a stable path | Restructured — stronger guarantee |

## Factory root (`factory.yaml` → `software-factory.yaml`)

| OFS field | CSFS field | Status |
| --- | --- | --- |
| `name` | `name` | Unchanged |
| `description` | `description` | Unchanged |
| `codeForges` | `codeHosts` | Renamed |
| `repositories[].owner/name/codeForge/deferred` | `repositories[].owner/name/codeHost/deferred` | Renamed |
| `secrets` (factory-level, unique) | `secrets` | Unchanged |
| `mcpServers` | `mcpServers` | Unchanged |
| `hooks` | `policyHooks` | Renamed — kept distinct from the new check gates (§5.2) |
| `networkPolicy` | `networkPolicy` | Unchanged |
| `cloudProviders.{aws,gcp}` | `cloudIdentities.{aws,gcp}` | Renamed |
| `integrations[].type` | `integrations[].type` | Unchanged |
| `workerDefaults` | `agentDefaults` | Renamed |
| `scorerDefaults` | `evaluatorDefaults` | Renamed |
| `blueprint` | `pipeline` | Renamed |
| (none) | `agentDefaults.validatedBy` | Added — lightweight answer to issue #4, §8.2 |

## Agents (`workers/<name>/worker.md` → `agents/<name>/agent.md`)

| OFS | CSFS | Status |
| --- | --- | --- |
| `description` | `description` | Unchanged |
| `workerRole` enum `foreman\|triage\|spec\|implement\|review\|verify\|custom` | `role` enum `lead\|triage\|spec\|implement\|review\|verify\|custom` | Renamed (`foreman` → `lead`) |
| Exactly one effective `foreman` | Exactly one effective `role: lead` | Renamed |
| `spawnableBy` | `spawnableBy` | Unchanged |
| `model` / `harness` mutual exclusion and inheritance | Same | Unchanged |
| `runner` | `environment` | Renamed |
| `secrets`, `mcpServers`, `requiredRepos` | Same | Unchanged |
| `hooks` (worker-level) | `policyHooks` | Renamed |
| `networkPolicy` (worker-level) | Same | Unchanged |
| `extends: warp/<roster>/<name>@<selector>` | `import: { source, version }` | Restructured — vendor-neutral; see §9 and the "Shared components" row below |
| Extending a shared worker: resolve base, then local frontmatter; `harness` merges by field; body fills `additional_instructions` | Same mechanics, `additionalInstructions` camelCase | Unchanged |
| `params` requires `extends` (`dependentRequired`) | `params` requires `import` | Unchanged |

## Skills

| OFS | CSFS | Status |
| --- | --- | --- |
| `SKILL.md` convention, worker-scoped precedence over factory-wide | Same | Unchanged |

## Shared components (OFS §4.1, "Warp hosted shared factory components")

| OFS | CSFS | Status |
| --- | --- | --- |
| `warp/<name>@<selector>` (blueprint), `warp/<roster>/<name>@<selector>` (worker) — resolves only inside Warp's own hosting | `import: { source: "<runtime-defined-uri>", version: "<selector>" }` for both agents and pipelines — a runtime MUST document a customer-resolvable path for every `source` scheme it accepts (`SPEC.md` §9) | Restructured — this is CSFS's core portability requirement (goal item 5). CSFS reserves no vendor's namespace in `source`. |
| Runtime resolves highest non-withdrawn release admitted by selector; retains last-good on failure | Same policy, stated generically for any runtime (`SPEC.md` §3.4/§4.4) | Unchanged |
| Runtime MUST error, not silently omit, on unresolvable reference | Same | Unchanged |

## Issue #11 — scoped Warp-hosted skill references

| OFS proposal | CSFS | Status |
| --- | --- | --- |
| `source.warp: warp/<name>@<selector>` as a skill-reference extension | Not adopted as a dedicated mechanism; `import` (above) already generalizes "reference a versioned shared component from any source" | Roadmap — a dedicated skill-registry selector syntax is deferred until a candidate registry exists to design against (`SPEC.md` §14) |

## Pipeline (`blueprint` → `pipeline`)

| OFS | CSFS | Status |
| --- | --- | --- |
| `blueprint.worker` (must resolve to foreman) | `pipeline.agent` (must resolve to lead) | Renamed |
| `blueprint.start.to` | `pipeline.start.to` | Unchanged |
| `blueprint.stages` | `pipeline.stages` | Unchanged |
| Leaf stage (`prompt`), inline nested scope (`start`+`stages`), imported scope (`extends`+`to`) | Same three stage kinds, `import`+`to` for the imported kind | Unchanged |
| Stage name uniqueness, reserved names `start`/`end`/`foreman` | Same, reserved names `start`/`end`/`lead` | Renamed |
| Inline vs. child-run dispatch by worker identity | Same, by agent identity | Unchanged |
| `blueprintStage.inputs` / `.outputs` (child-run context binding) | `stage.inputs` / `stage.outputs` | Unchanged |
| Containment acyclicity; root foreman not nested | Same, root lead not nested | Unchanged |
| `start.to` targets sibling stages only | Same | Unchanged |
| Edge `{ stage, when }`, ordered conditional list | Same | Unchanged |
| `end` reachable from `start`; disconnected stages permitted | Same | Unchanged |
| `gates` (human only) | Split into `approvals` (human, §5.1) and `checks` (deterministic, §5.2); see below | Restructured — goal items 1 and 2 |
| `extends` (shared blueprint), `params`, `staffing` (incl. `staffing.foreman`), `workers`, `gateOverrides` | `import`, `params`, `staffing` (incl. `staffing.lead`), `agents`, `gateOverrides` | Renamed field names, mechanics unchanged |
| (none) | `agentFrom: { fact, map }` on a leaf stage | Added — direct adoption of issue #10 |
| (none) | Fan-out edge `{ stages: [...] }` and join edge `{ stage, join: [...] }` | Added — direct adoption of issue #9 |
| (none) | External-event edge `{ stage, on: {source, event, filter?}, when? }` | Added — direct adoption of issue #8 |
| (none) | `pipeline.closesOn: [{ on, from?, when? }]` | Added — direct adoption of issue #7 |

## Issue #2 — command-based check gate, hooks, config checks

| OFS proposal | CSFS | Status |
| --- | --- | --- |
| A `check` gate: runs a command in the stage's runner, exit 0 opens the gate, non-zero blocks, output kept for the record | `checks.<name>` on a stage: `command`, `workingDirectory`, `timeoutSeconds`, `retries.{max,backoffSeconds}`, `onFailure: block\|warn` (`SPEC.md` §5.2) | Adopted — goal item 2, with explicit retry limits added |
| Warp's `hooks` (`onAsk: deny\|fail_run`) brought into the open spec | `policyHooks`, same `onAsk` semantics (`SPEC.md` §3.3) | Adopted, renamed |
| Warp's `factoryConfigChecks` brought into the open spec | Not adopted as a separate mechanism; its intent (gate on the state of the factory's own configuration) overlaps with `agentDefaults.validatedBy` (issue #4) and with check gates run on the factory tree itself | Not adopted — redundant with existing primitives |

## Human gates (new: approval gates, OFS `blueprintGate`)

| OFS | CSFS | Status |
| --- | --- | --- |
| `gates.<name>.{when, prompt, outputs}` | `approvals.<name>.{kind, when, prompt, outputs, requiredApprovers}` | Restructured — goal item 1 adds `kind` (`spec\|design\|diff\|custom`) and `requiredApprovers`, and requires the runtime to record approver identity, decision, and time in the evidence record (`SPEC.md` §5.1, §13) |
| No requirement to record who approved | `SPEC.md` §5.1: a runtime MUST record approver identity; §13: an agent MUST NOT satisfy its own gate | Added |

## Automations (`automations/<name>/automation.md` → `triggers/<name>/trigger.md`)

| OFS | CSFS | Status |
| --- | --- | --- |
| `triggers[].{provider, event, filter, schedule}` | `on[].{source, event, filter, schedule}` | Renamed (`provider` → `source`) |
| `triggers[].schedule.cron` | `on[].schedule.cron` | Unchanged |
| `triggers[].schedule.name` | `on[].schedule.name` | Unchanged |
| `displayName` | `displayName` | Unchanged |
| `enabled` | `enabled` | Unchanged |
| `worker` (default foreman) / `stage` mutual exclusion | `agent` (default lead) / `stage` | Renamed |
| `model`, `harness`, `runner`, `secrets`, `mcpServers`, `requiredRepos` — forbidden together with `stage` | Same fields, `runner` renamed `environment` | Renamed (one field) |
| Stage-targeted automation forbids per-run overrides | Same | Unchanged |
| Scheduled trigger requires `schedule.cron`, UTC, one unnamed inline schedule | Same | Unchanged |
| Filter AND semantics, absent key wildcard | Same | Unchanged |
| Provider/event vocabulary is runtime-defined | `source`/`event` vocabulary is runtime-defined | Unchanged — CSFS additionally reuses this shape for edge-level `on` (issue #8) and `closesOn` (issue #7) |

## Runners (`runners/<name>.yaml` → `environments/<name>.yaml`)

| OFS | CSFS | Status |
| --- | --- | --- |
| `description` | `description` | Unchanged |
| `setupCommands`, `instanceShape.{vcpus,memoryGb}`, `capabilities.computerUse` | Same | Unchanged |
| `platform.{os,arch,linux.dockerImage,mac.version}`, Linux/macOS/Windows mutual exclusion | Same, field renamed `linux.dockerImage` → `linux.image` to not imply a specific container runtime | Renamed |
| `registryCredentialSecretName` | Same | Unchanged |

## Webhooks (`webhooks/<name>.yaml`)

| OFS | CSFS | Status |
| --- | --- | --- |
| `authMode`, `signatureScheme`, `secretName`, `deliveryIdHeader`, `enabled` | Identical fields | Unchanged |

## Scorers (`scorers/<slug>/scorer.md` → `evaluators/<slug>/evaluator.md`)

| OFS | CSFS | Status |
| --- | --- | --- |
| `name`, `description` | Same | Unchanged |
| `workers` / `stages` / `scopeMode: task` mutual exclusion | `agents` / `stages` / `scopeMode: task` | Renamed |
| `labels[].{value,score,description}`, `passingScore`, `samplingRate` | Same | Unchanged |
| `output: classification` | Dropped — classification is the only output form CSFS v0.1 defines, so the field would always hold one value; a runtime MAY add other forms under an `x-` key | Not adopted — redundant field |
| Independent `scorerDefaults` (no `model` inheritance from `workerDefaults`) | `evaluatorDefaults`, same isolation | Unchanged |

## Benchmarks (`benchmarks/<suite>/` → `trials/<suite>/`)

| OFS | CSFS | Status |
| --- | --- | --- |
| Suite `name`, `worker`/`stage`/`scopeMode` mutual exclusion | `name`, `agent`/`stage`/`scopeMode` | Renamed |
| `correctnessScorer.{model,runner}` override | Not adopted as a dedicated field (both sub-fields fall with it); a trial's correctness grading is itself a check gate or evaluator a factory author wires up, which already carries `model`/`environment` overrides | Not adopted — redundant with existing primitives |
| `configurations[].workers[].{worker, model\|harness}` | `configurations[].agents[].{agent, model\|harness}` | Renamed |
| `tasks` (ordered slugs, 1:1 with files) | `cases` (ordered slugs, 1:1 with files) | Renamed |
| Task `title`, `prompt`, `successCriteria`, `tags`, `startingRepoRefs` pinned to 40-hex SHAs | Case: identical fields | Unchanged |
| `startingRepoRefs[]` shorthand string form `"<host>:<owner>/<repo>@<sha>"` | Not adopted; only the structured `{codeHost, owner, repo, ref}` object form exists | Not adopted — redundant encoding of the same four fields, and parsing a colon/slash/at-delimited string is more failure-prone than reading an object |

## Issue #4 — record which benchmark run validated the configuration

| OFS proposal | CSFS | Status |
| --- | --- | --- |
| Validation reference (suite, run id, date, result) on the factory or a worker | `agentDefaults.validatedBy: { trial, runId, at, result }` (`SPEC.md` §8.2) | Adopted, lightweight |
| Automatic "not yet validated" state when model/harness/skills/prompts/runner image drift from what the run used | Not adopted as an enforced mechanism in v0.1; `SPEC.md` §8.2 only says a runtime SHOULD treat drift as unvalidated | Roadmap — `SPEC.md` §14, pending implementation experience |
| Run record (suite, scorer/rubric versions or digest, task set, outcome) | Partially covered by the evidence record's `scenarios`/`cost` fields for a single run; no dedicated multi-run trial-record resource in v0.1 | Roadmap |

## Issue #3 — roles/credentials/lanes resource model

| OFS proposal | CSFS | Status |
| --- | --- | --- |
| Separate `nodes`, `accounts`, `credentials`, `tools`, `capabilities`, `roles`, `lanes` resources; a role's permissions come only from its capabilities | Not adopted in v0.1. An agent's permissions stay inline (`secrets`, `mcpServers`, `policyHooks`, `networkPolicy`, §3), and CSFS defines no queue/lane model | Roadmap — `SPEC.md` §14. The proposal solves a real access-control and queueing gap, but decomposing it correctly needs more implementation experience than a v0.1 draft should commit to; splitting it out later is additive, not breaking |

## Evidence (new, goal item 4)

| OFS | CSFS | Status |
| --- | --- | --- |
| No evidence or attestation concept | in-toto Attestation Statement v1, `predicateType: https://csfs.dev/evidence/v0.1` (placeholder host), recording agent+model, spec ref, gate/approver results, check results, scenario results, token cost, retries, commit/PR (`SPEC.md` §7, `schema/evidence-0.1.schema.json`) | Added |

## Holdout scenarios (new, goal item 3)

| OFS | CSFS | Status |
| --- | --- | --- |
| No holdout concept; benchmarks are visible to the configuration being compared | `scenarios/<suite>/{suite.yaml,cases/*.yaml}`: acceptance criteria withheld from the implementing agent; `satisfaction = passed/total` against `minSatisfaction`; agent sees only failed case identifiers (`SPEC.md` §8.1) | Added |

## Portability (new framing, goal item 5)

| OFS | CSFS | Status |
| --- | --- | --- |
| `x-` extension keys allowed by the public schema, but Warp's own runtime dialect (`v1alpha1`) sets `additionalProperties: false` with no `x-` allowance, and shared components resolve only inside Warp's hosting | `SPEC.md` §9 makes both a MUST for any conformant runtime: accept `x-` keys, and document a customer-resolvable path for every reference kind | Restructured — this is the central vendor-neutrality guarantee CSFS adds over OFS's as-practiced behavior |

## Security considerations

| OFS | CSFS | Status |
| --- | --- | --- |
| No dedicated security-considerations section in `SPEC.md` | `SPEC.md` §13: secrets-never-in-tree, approval self-satisfaction ban, check-gate sandboxing, holdout isolation, evidence-record minimization, import supply-chain risk | Added |

---

## Outline: importing an OFS 0.2 tree into CSFS

A mechanical importer from an OFS `factory.yaml` tree to a CSFS `software-factory.yaml` tree would, in order:

1. **Rename the root file and directories** per the table above (`factory.yaml` → `software-factory.yaml`; `workers/` → `agents/`; `worker.md` → `agent.md`; `automations/` → `triggers/`; `automation.md` → `trigger.md`; `runners/` → `environments/`; `scorers/` → `evaluators/`; `scorer.md` → `evaluator.md`; `benchmarks/` → `trials/`; `tasks/` → `cases/`).
2. **Rewrite field names** per-file using the tables above (`schemaVersion` → `csfsVersion`, with the version string reset to `"0.1"`; `workerRole: foreman` → `role: lead`; `codeForges`/`codeForge` → `codeHosts`/`codeHost`; `hooks` → `policyHooks`; `workerDefaults`/`scorerDefaults` → `agentDefaults`/`evaluatorDefaults`; `blueprint` → `pipeline`; `provider` → `source` on every trigger/event shape; `runner` → `environment`; `dockerImage` → `image`).
3. **Rewrite `extends` references.** An OFS `warp/<name>@<selector>` or `warp/<roster>/<name>@<selector>` reference has no portable equivalent, since it names Warp's own hosting; the importer MUST flag every such reference for manual replacement with a CSFS `import: { source, version }` pointing at a customer-resolvable location, and MUST NOT invent one.
4. **Split `gates` into `approvals` and `checks`.** Every OFS `blueprintGate` becomes a CSFS `approvals` entry; the importer should prompt for a `kind` (`spec`/`design`/`diff`/`custom`), defaulting to `custom` when it cannot infer one from the gate's name or prompt text. OFS has no check-gate equivalent to migrate, since it postdates OFS 0.2.0 only as issue #2.
5. **Leave `x-` keys untouched.** They carry across unchanged, since both specs use the same convention; the importer should warn that a `x-warp:` key will not resolve on a non-Warp runtime (§9) even though it remains syntactically valid.
6. **Emit, do not infer, the new v0.1-only resources.** `scenarios/`, `evidence/`, `closesOn`, fan-out/join edges, `on` edges, and `agentFrom` have no OFS source to migrate from; the importer leaves them absent rather than guessing at them, and a human author adds them where CSFS's new guarantees are wanted.
