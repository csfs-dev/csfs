import { test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { join } from "node:path";

test("conformance validator checks nested evidence records", () => {
  const result = spawnSync(process.execPath, [join(import.meta.dirname, "..", "conformance", "validate.mjs")], {
    encoding: "utf8",
  });
  assert.equal(result.status, 0, result.stdout + result.stderr);
  assert.match(result.stdout, /  ok   evidence-path\/evidence\/run-1\/0\.dsse\.json  \[evidence\]/);
});
