# Contributing to CSFS

CSFS changes through an open RFC process. This keeps the spec's direction visible and gives anyone affected by a change a chance to object before it lands, not after.

## Proposing a change

1. Open an issue describing the problem, not just the proposed field. State what a factory author or runtime cannot currently express, and why the gap matters in practice. A proposal that only shows a wished-for YAML snippet, with no case that motivates it, will be asked for one.
2. If the proposal has rough consensus after discussion, open a pull request that changes `SPEC.md`, the relevant schema under `schema/`, and at least one example under `examples/` that exercises the new behavior. A schema change with no example is incomplete.
3. Run `npm run validate` and paste its output in the pull request. Add a fixture under `conformance/valid/` or `conformance/invalid/` for the new behavior.
4. If the change adds or renames a concept or field, update `docs/naming.md` in the same pull request.

## What requires an RFC issue first, versus a direct pull request

- **RFC issue first:** anything that adds a required field, changes execution semantics (§4–§8 of `SPEC.md`), or changes what a conformant runtime must do.
- **Direct pull request, no RFC:** a typo, a broken link, an example that doesn't validate, or a clarification that doesn't change meaning.

## Versioning discipline

Within `0.x`, a pull request may add an optional field or a new resource kind without a major-version bump, but must not change the meaning of an existing required field (`SPEC.md` §11). A breaking change needs its own version bump and must keep the superseded schema resolvable, per the same section.

## CI

Every pull request and every push to `main` runs three jobs:

- **`node`** — `npm ci && npm run validate`, the Node conformance validator.
- **`go`** — `CGO_ENABLED=0 go build ./... && go test ./... && go vet ./...`, the Go validator.
- **`bowtie`** — runs the keyword-gate script's own unit tests with `node --test scripts/*.test.mjs`, then builds the `santhosh-tekuri/jsonschema/v6` version pinned in `go.mod` into the Bowtie harness image, runs it against the official JSON Schema Test Suite, and gates on any failure that touches a keyword `schema/*.json` actually uses. A full summary (JSON, Markdown and the raw report) is uploaded as the `bowtie-summary` artifact on every run.

To run the same checks locally:

```sh
npm ci && npm run validate
CGO_ENABLED=0 go build ./... && go test ./... && go vet ./...
node --test scripts/*.test.mjs
```

Reproducing the `bowtie` job locally takes a few extra steps: clone `bowtie-json-schema/go-jsonschema`, point its `go.mod` at the `jsonschema/v6` version this repo's `go.mod` requires (`go mod edit -require=... && go mod tidy`), `docker build` it as a local image, install the `bowtie` CLI (`uv tool install bowtie-json-schema`), clone `json-schema-org/JSON-Schema-Test-Suite`, and run `bowtie suite -i <image> --dialect <dialect from schema/*.json's $schema> <suite>/validation/tests > report.jsonl`. Then gate the result with `node scripts/bowtie-gate.mjs gate --schema-dir schema report.jsonl`.

## Code of conduct

Disagree about the spec, not about people. Review the substance of a proposal; assume good faith in why someone wants a change, even when you think it's wrong.
