import assert from "node:assert/strict";
import test from "node:test";
import replay from "./replay.js";

const { snapshots, diagnose } = replay;

for (const [key, status, active, expired] of [
  ["pages", "duplicates", 2, 0],
  ["shard", "missing", 0, 0],
  ["report", "expired", 0, 1],
  ["handoff", "available", 1, 0],
]) {
  test(key + " reports " + status + " from its saved records", () => {
    const { artifacts, expected } = snapshots[key];
    const result = diagnose(artifacts, expected);
    assert.deepEqual([result.status, result.active, result.expired], [status, active, expired]);
  });
}

test("the public replay preserves the run and both artifact IDs", () => {
  const { runId, attempt, artifacts, expected } = snapshots.pages;
  assert.equal(runId, "46263619891");
  assert.equal(attempt, 2);
  assert.deepEqual(diagnose(artifacts, expected).matches.map((item) => item.id), ["15311197664", "15310363990"]);
});

test("partial names do not match exact artifact names", () => {
  assert.equal(diagnose(snapshots.pages.artifacts, "github").status, "missing");
});
