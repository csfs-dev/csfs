# Common Software Factory Spec (CSFS)

**Status: draft (v0.1).** CSFS is an open, vendor-neutral specification for defining an AI software factory: a system of agents that build software through named stages, under human approval gates and deterministic check gates, measured against held-out acceptance scenarios, with every change backed by a signed evidence record.

CSFS does not name or depend on any single runtime. [ONRISE Factory](https://github.com/onrise-factory) is the first implementation, but nothing in the normative text favors it, and a conformant factory tree must run on any runtime that implements this spec.

## Why another spec?

Warp's [Open Factory Spec](https://github.com/warpdotdev/open-factory-spec) (OFS) covers a similar directory-based factory format, and is a real influence on this one: see [`NOTICE`](./NOTICE) and [`docs/ofs-mapping.md`](./docs/ofs-mapping.md) for exactly what CSFS derives from it and what it renames, restructures, or adds. CSFS exists because:

- OFS's reference runtime (Warp Factories) accepts a private `v1alpha1` dialect that the public OFS schema does not validate, and OFS's shared-component references (`warp/<name>@<selector>`) resolve only inside Warp's own hosting. CSFS makes customer-resolvable references and `x-` extension acceptance a conformance requirement (`SPEC.md` §9), not a courtesy.
- OFS has no concept of a deterministic check gate, a holdout acceptance scenario, or a signed evidence record. CSFS adds all three as first-class (`SPEC.md` §5, §7, §8).
- OFS's human gates don't record who approved what. CSFS's approval gates do, and the evidence record carries that record forward.

## Status

This is a v0.1 draft, open for comment. Expect field names and structure to move before a 1.0. See `SPEC.md` §14 for what is deliberately deferred.

## Repository layout

```text
SPEC.md                      # the normative specification
schema/csfs-0.1.schema.json  # JSON Schema (2020-12) for software-factory.yaml and every resource file kind
schema/evidence-0.1.schema.json  # JSON Schema for an evidence record
examples/                    # valid, complete factory trees
docs/ofs-mapping.md          # OFS → CSFS field-by-field mapping
conformance/                 # valid/invalid fixtures and the validator script
NOTICE                       # OFS (MIT) attribution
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
