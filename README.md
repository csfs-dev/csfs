# Common Software Factory Spec (CSFS)

**Status: draft (v0.1).** CSFS is an open, vendor-neutral specification for defining an AI software factory: a system of agents that build software through named stages, under human approval gates and deterministic check gates, measured against held-out acceptance scenarios, with every change backed by a signed evidence record.

CSFS does not name or depend on any single runtime. [ONRISE Factory](https://github.com/onrise-factory) is the first implementation, but nothing in the normative text favors it, and a conformant factory tree must run on any runtime that implements this spec.

## Why another spec?

A factory format is only useful if a factory tree written for one runtime runs on another. CSFS exists because:

- Every reference a factory tree makes (imported agents and pipelines, images, MCP server URLs, secrets) has to resolve on infrastructure the customer controls, and every runtime has to accept the same files, including `x-` extension keys. CSFS makes both a conformance requirement (`SPEC.md` §9), not a courtesy.
- Deterministic check gates, holdout acceptance scenarios, and signed evidence records are first-class concepts (`SPEC.md` §5, §7, §8), not runtime-specific add-ons.
- Human approval gates record who approved what, and the evidence record carries that record forward.

## Status

This is a v0.1 draft, open for comment. Expect field names and structure to move before a 1.0. See `SPEC.md` §14 for what is deliberately deferred.

## Repository layout

```text
SPEC.md                      # the normative specification
schema/csfs-0.1.schema.json  # JSON Schema (2020-12) for software-factory.yaml and every resource file kind
schema/evidence-0.1.schema.json  # JSON Schema for an evidence record
examples/                    # valid, complete factory trees
docs/naming.md               # why each CSFS term was chosen
conformance/                 # valid/invalid fixtures and the validator script
NOTICE                       # third-party license notices
LICENSE                      # Apache-2.0, for schema/, conformance/, examples/
LICENSE-docs                 # CC-BY-4.0, for SPEC.md and other prose
CONTRIBUTING.md              # the RFC process for proposing a change
```

## How to validate

```sh
npm install
npm run validate
```

This runs `conformance/validate.mjs`, which validates every file in `examples/` against `schema/csfs-0.1.schema.json` or `schema/evidence-0.1.schema.json`, and checks that every fixture in `conformance/valid/` passes and every fixture in `conformance/invalid/` fails.

The validator checks JSON Schema structure only. It does not check the cross-file and execution rules `SPEC.md` states in prose (stage-graph reachability, exactly-one-lead-agent, holdout non-disclosure, and so on) — those require a runtime, which this repository does not ship. See `SPEC.md` §12 (Conformance) for the two conformance levels this leaves open to implementers.

## Contributing

CSFS changes through an open RFC process; see [`CONTRIBUTING.md`](./CONTRIBUTING.md).
