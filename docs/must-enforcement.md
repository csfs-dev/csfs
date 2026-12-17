# MUST / MUST NOT enforcement

This file lists every normative MUST or MUST NOT in `SPEC.md` (RFC 2119, §1) and how it is checked, so a gap between what the spec requires and what the schemas plus `conformance/validate.mjs` actually enforce is visible in one place rather than found one cross-review at a time.

Each row names:
- **Enforcement**, one of:
  - a **schema path** — a `$defs` keyword in `schema/csfs-0.1.schema.json` or `schema/evidence-0.1.schema.json` that rejects the violation;
  - a **conformance fixture** — the file under `conformance/valid/` or `conformance/invalid/` (or an `examples/` document) that exercises it;
  - **parser-level** — rejected before a schema ever sees the document (the YAML or Markdown reader itself fails);
  - **runtime-only**, with the reason it cannot be reduced to a structural check on one document.
- Several rows share one SPEC.md line when that line states more than one MUST.

A rule marked schema-enforced is checked by `npm run validate`; a rule marked runtime-only is not — a conformant runtime must still implement it, but no fixture in this repository can prove or disprove it from a single factory tree's shape.

## §1 Scope and terminology

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L13 | A conformant factory tree MUST run on any runtime that implements this spec. | Runtime-only — this is a claim about runtime behavior across many implementations, not a property of one document. |
| L13 | A factory tree MUST NOT require a reference only one vendor's infrastructure can resolve. | See §9 rows below (L311–L314); same rule, restated here as the scope-level framing. |
| L21 | Exactly one agent MUST hold the `lead` role. | Runtime-only, cross-file: it is a count over every file in `agents/`, which a schema that validates one file at a time cannot express. Same rule as L107. |

## §2 Document model

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L66 | A runtime MUST reject a document with a duplicate YAML mapping key. | Parser-level: `js-yaml`'s `load()` (used by `conformance/validate.mjs` and expected of any CSFS runtime) throws on a duplicate key by default; schema validation never runs on such a document. Not exercised by a named fixture, since the failure is a parse-time exception, not a schema rejection. |
| L70 | `evaluator.md`'s body MUST be non-empty. | `conformance/validate.mjs`'s "Markdown body content" pass (`readBody`), checked for every `evaluators/*/evaluator.md` under `examples/` and for `conformance/invalid/evaluator--empty-body.md`. This was a real gap: before this audit, `readFrontmatter` discarded the body entirely and nothing checked it. |
| L75 | A factory tree MUST declare `csfsVersion: "0.1"`. | `csfs-0.1.schema.json#/properties/csfsVersion` (`required` + `const: "0.1"`). Fixtures: `conformance/invalid/root--missing-csfsversion.yaml` (missing), `conformance/invalid/root--wrong-csfsversion.yaml` (`"0.2"`, added this round). |
| L75 | A runtime MUST select the schema matching the declared version. | Runtime-only: which schema file a runtime loads is a runtime decision, not a document property. |
| L75 | A runtime MUST reject a tree declaring a version it does not implement. | Same mechanism as the `csfsVersion` row above: this schema only accepts the literal `"0.1"`, so any other value is already rejected. |
| L76 | A runtime MUST preserve `x-` keys and MUST NOT reject a document for their presence. | Schema: every object with `additionalProperties: false` in `csfs-0.1.schema.json` also carries `patternProperties: {"^x-": {}}` (verified by a one-off audit script during this round; three gaps found and fixed: `promptParam`'s text-object branch, `importGateOverrides`' per-gate patch object, and `stage.prompt`'s `{file}` object). Conformance: the "x- extension canary" pass re-validates every example and valid fixture with an `x-` key injected into each closed object. |
| L85 | A Linux environment (or one omitting `platform`) MUST declare `platform.linux.image`. | `csfs-0.1.schema.json#/$defs/environment/allOf/0`. Fixture: `conformance/invalid/environment--linux-missing-linux-key.yaml`. |
| L85 | A Linux environment MUST NOT also declare `platform.mac`. | Same `$defs/environment/allOf/0` branch. Fixture: `conformance/invalid/environment--linux-with-mac.yaml` (added this round — the existing macOS fixture tested the opposite direction only). |
| L86 | A macOS environment MUST NOT declare `platform.linux`. | `$defs/environment/allOf/1`. Fixture: `conformance/invalid/environment--macos-with-linux.yaml`. |
| L87 | A Windows environment MUST NOT declare `platform.linux`. | `$defs/environment/allOf/2`. Fixture: `conformance/invalid/environment--windows-with-linux.yaml` (added this round). |
| L87 | A Windows environment MUST NOT declare `platform.mac`. | Same `$defs/environment/allOf/2` branch. Fixture: `conformance/invalid/environment--windows-with-mac.yaml`. |
| L95 | `secretName` is REQUIRED on a webhook. | `csfs-0.1.schema.json#/$defs/webhook` (`required`). Fixture: `conformance/invalid/webhook--missing-secretname.yaml` (added this round — no prior fixture omitted it). |
| L95 | The signing secret or bearer token value itself MUST NOT appear in the file. | Runtime-only: this is about the *content* of an otherwise well-typed string, which a schema cannot distinguish from any other string. |
| L96 | `signatureScheme` is REQUIRED when `authMode: signature`. | `$defs/webhook/allOf/0` (`if`/`then`). Fixture: `conformance/invalid/webhook--signature-without-scheme.yaml`. |
| L96 | `signatureScheme` MUST NOT be set for any other `authMode`. | Same `$defs/webhook/allOf/0` branch, its `else`. Fixture: `conformance/invalid/webhook--signature-scheme-without-signature-mode.yaml` (added this round). |
| L97 | `deliveryIdHeader` MUST be a syntactically valid HTTP header name. | `$defs/httpHeaderName` (RFC 9110 token pattern, added this round). Fixture: `conformance/invalid/webhook--delivery-id-invalid-token.yaml`. |
| L97 | `deliveryIdHeader` MUST NOT name a credential-bearing header. | `$defs/credentialBearingHeader`. Fixture: `conformance/invalid/webhook--delivery-id-authorization.yaml`. |

## §3 Agents

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L107 | A factory MUST have at least one effective agent and exactly one effective lead. | Runtime-only, cross-file (see L21). |
| L108 | `spawnableBy` MUST NOT be set when `software-factory.yaml` declares a `pipeline`. | Runtime-only, cross-file: `spawnableBy` lives in an `agents/*/agent.md` file; `pipeline` lives in `software-factory.yaml`. A single-file schema cannot see both. |
| L109 | Exactly one of `model` or `harness` MUST be set at `agentDefaults`. | `$defs/modelXorHarnessRequired` (`oneOf`). Fixtures: `conformance/invalid/root--model-and-harness.yaml` (both set), `conformance/invalid/root--missing-model-and-harness.yaml` (neither set, added this round). |
| L110 | If `environment` is set, a matching `environments/<name>.yaml` MUST exist. | Runtime-only, cross-file: the referenced file's existence is outside what a schema for one document can check. |

## §3.3 Policy hooks

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L136 | A runtime MUST still run the factory-wide hook sources after an agent's own list. | Runtime-only: execution-order behavior, not a document shape. |
| L138 | A runtime that cannot enforce a declared hook format MUST reject the run. | Runtime-only: a capability check at execution time. |

## §4 Pipeline

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L154 | The root scope's `agent` MUST resolve to the lead agent. | Runtime-only, cross-file: resolving `agent` to a role requires reading `agents/*/agent.md`. |
| L158 | A compound stage MUST use `agent`, never `agentFrom` (`agentFrom` is leaf-only). | `$defs/stage/else/oneOf` (restructured this round into three branches: leaf-with-`agent`, leaf-with-`agentFrom`, compound-with-`agent`; none of the three permits `agentFrom` together with `start`/`stages`). Fixtures: `conformance/invalid/stage--agentfrom-on-compound.yaml`, `conformance/valid/stage--agentfrom-leaf.yaml`. **Correction (delta review pass 3):** this row previously also claimed an imported scope "MUST use `agent`" under this same path. That was backwards: `$defs/stage/else` only applies when `import` is *not* set; an imported scope sets neither `agent` nor `agentFrom` at all (see the L181 row immediately below, which is what actually governs it, via the sibling `if`/`then` branch that *forbids* `agent` there). SPEC.md's own L158 wording has been corrected to stop asserting the opposite. |
| L158 | A fact value absent from `agentFrom.map` MUST block the run. | Runtime-only: depends on the fact's actual value at run time. |
| L158 | A runtime MUST NOT fall back to another agent when a fact value is unmapped. | Runtime-only, same reason. |
| L159 | Agent containment MUST be acyclic; the lead agent MUST NOT be staffed inside a nested scope. | Runtime-only, cross-file: detecting a cycle requires resolving every stage's `agent` across `agents/*/agent.md` and the full stage graph, not a property JSON Schema can express. |
| L160 | `start.to` MUST NOT resolve to `end`. | `$defs/startEdges` / `$defs/notEnd` (added this round). Fixture: `conformance/invalid/start--to-end.yaml`. |
| L160 | Every scope's graph MUST offer at least one route from `start` to `end`. | Runtime-only: graph reachability across a stage map is not expressible as a JSON Schema constraint. |
| L172 | A runtime MUST reject a `join` naming a stage unreachable from a preceding fan-out. | Runtime-only: graph analysis across `to` edges. |
| L172 | A runtime MUST reject a cycle among fan-out/join pairs. | Runtime-only, same reason. |
| L180 | At `pipeline.import`, `agent`/`start`/`stages` MUST NOT also be set. | `$defs/pipeline`'s `if`/`then`. Fixture: `conformance/invalid/pipeline--import-and-agent.yaml` (added this round — no prior fixture exercised this branch at all). |
| L181 | An imported-scope stage's `agent`/`prompt`/`start`/`stages` MUST NOT be set alongside `import`. | `$defs/stage`'s `if: required:[import]` / `then` branch. Fixture: `conformance/invalid/stage--import-and-agent.yaml` (added this round — same gap as above, one level down). |
| L182 | Cyclic import chains MUST be rejected. | Runtime-only: resolving an import chain spans files and, for a non-local `source`, a registry outside this tree. |

## §5 Gates

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L209 | `kind` MUST be one of `spec`, `design`, `diff`, `custom`. | `$defs/approvalGate` (`enum`). Fixture: `conformance/invalid/approvalGate--bad-kind.yaml`. |
| L213 | A runtime MUST record each approver's identity, decision, and time, and include it in the evidence record. | The *shape* is schema-enforced: `evidence-0.1.schema.json`'s `predicate.approvals[].approvers[]` requires `id`, `decision`, `decidedAt`. Fixtures: `conformance/valid/statement--with-approval.json`, `conformance/invalid/statement--approver-missing-decision.json` (both added this round — before them, every approvals array in every fixture was empty, so this requirement had zero test coverage in either direction). Whether a runtime's record is *truthful* is runtime-only. |
| L234 | A runtime MUST record every check attempt (command, exit code, duration). | `predicate.checks[].attempts[]` required fields. Exercised by `examples/evidence-record.json`'s `test` check, which records two attempts. |
| L240 | A runtime that cannot execute a check or enforce an approval MUST reject the run rather than skip the gate. | Runtime-only: an execution-time capability check. |

## §6 Triggers

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L250 | A trigger MUST declare at least one entry in `on`. | `$defs/trigger` (`required` + `on.minItems: 1`). Fixture: `conformance/invalid/trigger--empty-on.yaml` (added this round). |
| L251 | A trigger targets `agent` or `stage`, never both. | `$defs/trigger/allOf/1` (`if: required:[stage] then: not agent`, and other overrides). Fixture: `conformance/invalid/trigger--agent-and-stage.yaml` (added this round). |
| L251 | Targeting `stage` requires a `pipeline` in `software-factory.yaml`. | Runtime-only, cross-file. |
| L251 | Targeting `stage` MUST reference an existing stage. | Runtime-only, cross-file: stage names live in `software-factory.yaml`'s `pipeline.stages`. |
| L251 | Targeting `stage` MUST NOT set per-run overrides (`model`, `harness`, `environment`, `secrets`, `mcpServers`, `requiredRepos`). | Same `$defs/trigger/allOf/1` branch as above. Fixture: `conformance/invalid/trigger--stage-with-override.yaml` (added this round). |
| L252 | A scheduled entry (`source: schedule`, `event: cron_fired`) MUST declare `schedule.cron`. | `$defs/eventRef/allOf/0` (`if`/`then`). Fixture: `conformance/invalid/eventRef--schedule-without-cron.yaml` (added this round). |
| L252 | A non-scheduled entry MUST NOT declare `schedule`. | Same `$defs/eventRef/allOf/0` branch, its `else`. Fixture: `conformance/invalid/eventRef--unexpected-schedule.yaml` (added this round). |

## §7 Evidence

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L261 | Every change a factory proposes MUST be backed by an evidence record. | Runtime-only: whether one was produced at all for a given change is a process fact, not a property of a record one already has. |
| L261 | A runtime MUST reject an evidence record whose `signatures` list is empty. | `evidence-0.1.schema.json` (`signatures.minItems: 1`). Fixture: `conformance/invalid/evidence--empty-signatures.json`. |
| L261 (implicit, "an unsigned statement does not qualify") | A signature MUST actually verify against the signer's key. | **Fixed this round.** `conformance/validate.mjs` now cryptographically verifies every signature's DSSE pre-authentication encoding against a public key in `conformance/keys/` before accepting an evidence record. Fixtures: `examples/evidence-record.json` and `conformance/valid/evidence--minimal.json` carry real Ed25519 signatures over a real throwaway keypair (public half only, see `conformance/keys/example-ed25519.pub`); `conformance/invalid/evidence--tampered-payload.json` reuses a valid signature over a different payload and must fail verification. |
| L263 | A runtime MUST treat `predicateType`'s URI as opaque, never dereference it. | Runtime-only: a behavioral restriction on what the runtime does with a string, not a property of the string itself. |
| L275 | `cost` MUST report at least `inputTokens`, `outputTokens`, `retries`. | `evidence-0.1.schema.json`'s `predicate.cost` (`required`). Exercised by every evidence fixture and example. |
| L276 | `changeRefs` MUST name at least `commit` and `repository`. | Same schema, `predicate.changeRefs` (`required`). |
| L278 | A runtime MUST NOT omit a gate or scenario suite that applied, even to report failure. | Runtime-only, cross-file: knowing which gates "applied" to a stage requires reading that stage's definition in `software-factory.yaml` and comparing it against the record. |
| L278 | A runtime MUST NOT emit a record with an empty `cost` or `changeRefs` object. | Same mechanism as L275/L276 — `required` subfields make an empty object structurally impossible. |
| L278 | A correction MUST be a new, separately signed record whose `supersedes` names the one it corrects. | Partially schema-enforced: `predicate.supersedes` exists and is typed. That a record claiming to be a *correction* actually sets it, and is validly re-signed, is runtime-only. |

## §8 Scenarios and trials

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L293 | A runtime MUST show the implementing agent only which case identifiers failed, never `title`/`acceptance`/`command`. | Runtime-only: this is about what the runtime exposes to the agent at run time, which no fixture document can represent. |

## §9 References and portability

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L311 | A reference MUST be resolvable using only customer-controlled infrastructure. | Runtime-only: depends on what a given `source` string actually points to, which is outside the schema's reach. |
| L311 | A runtime MUST NOT make resolving a reference require reaching the runtime vendor's own service. | Runtime-only, same reason. |
| L311 | A runtime MUST document a resolution path for every reference kind it supports. | Runtime-only: about the runtime's own documentation. |
| L312 | A runtime's documentation MUST say which `source` schemes it accepts. | Runtime-only, same reason as above. |
| L313 | Extension keys MUST be accepted by every conformant runtime. | This repository's own schema: covered by the L76 row (schema audit + canary). Whether *other* implementations comply is runtime-only. |
| L313 | A runtime MUST NOT set `additionalProperties: false` in a way that rejects an `x-` key. | Same as above. |
| L314 | A runtime MUST report an error if it cannot resolve a reference, not silently omit it. | Runtime-only: error-reporting behavior at run time. |

## §10 Extensions

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L322 | An extension key MUST NOT be required to satisfy this spec's normative rules. | Author-responsibility: a policy constraint on what an extension's author may design, not a property any single document's own validity can expose. |
| L323 | An extension key MUST be ignorable by a runtime that does not implement it, without producing an incorrect result for the rest of the document. | Same — author-responsibility, not mechanically checked here. |

## §11 Versioning

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L330 | A minor-version bump MUST NOT change the meaning of an existing required field. | Process-level: a constraint on how the spec itself evolves release to release, not checkable against one tree. |
| L330 | A runtime MUST refuse a tree declaring a `csfsVersion` it does not implement. | Same mechanism as the L75 row (`const: "0.1"`). Fixture: `conformance/invalid/root--wrong-csfsversion.yaml`. |
| L331 | A superseded schema version MUST remain published and resolvable at a stable path. | Process-level: about this project's own hosting practice over time, outside what any one version's conformance script can verify. |

## §13 Security considerations

| SPEC.md | Rule | Enforcement |
| --- | --- | --- |
| L351 | A runtime MUST NOT let an agent satisfy its own approval gate. | Runtime-only: detecting that the recorded approver *is* the implementing agent is an identity check at run time, not a shape the approver record itself reveals. |
| L353 | A runtime MUST isolate holdout content from the agent under evaluation, inaccessible to any tool call. | Runtime-only: sandboxing behavior, not a document property. |

## What this audit changed

Building this table surfaced five gaps where a MUST had no enforcement at all (not just a thin fixture), which this round fixed:

1. **`evaluator.md` body non-emptiness** (L70) had no check whatsoever — `validate.mjs` discarded the Markdown body after reading frontmatter. Added the "Markdown body content" pass and `conformance/invalid/evaluator--empty-body.md`.
2. **Evidence record signatures were never cryptographically verified** (L261) — `validate.mjs` checked the envelope's shape but not that a signature actually matches its payload. Added real DSSE verification against `conformance/keys/`, a real signed example and fixture, and a tampered-payload fixture that must fail verification.
3. **`deliveryIdHeader` accepted any non-empty string** (L97), including one with a space, because the schema never checked HTTP token syntax. Added `$defs/httpHeaderName` and applied it to both `webhook.deliveryIdHeader` and `mcpServerEntry.headers`' key names.
4. **Three closed schema objects lacked the `^x-` extension carve-out** (L76) — found by a static audit of every `additionalProperties: false` node, not by a fixture, since no existing fixture happened to exercise those three objects at all.
5. **`approvals[].approvers[].decision` had zero test coverage** (L213) in either direction — every fixture and example with a non-empty evidence record used an empty `approvals` array. Added `conformance/valid/statement--with-approval.json` and `conformance/invalid/statement--approver-missing-decision.json`.

Several more rows (the Linux/Windows platform combinations, the pipeline- and stage-level `import` exclusivity, the trigger `agent`/`stage` exclusivity, and the `eventRef` schedule rules) were already correctly enforced by the schema but had never been exercised by a dedicated fixture — a gap in test coverage, not in the schema itself. This round added one fixture per such branch so a future edit that accidentally weakens one of these rules fails `npm run validate` instead of going unnoticed.
