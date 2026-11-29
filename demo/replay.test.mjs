import assert from "node:assert/strict";
import test from "node:test";
import replay from "./replay.js";

const { snapshots, diagnose, diagnoseShards } = replay;

for (const [key, status, active, expired] of [
  ["pages", "duplicates", 2, 0],
  ["report", "expired", 0, 1],
  ["handoff", "available", 1, 0],
]) {
  test(key + " reports " + status + " from its saved records", () => {
    const { artifacts, expected } = snapshots[key];
    const result = diagnose(artifacts, expected);
    assert.deepEqual([result.status, result.active, result.expired], [status, active, expired]);
  });
}

test("Playwright replay includes every expected shard and exact evidence", () => {
  const { artifacts, shards } = snapshots.shard;
  const result = diagnoseShards(artifacts, shards);
  assert.deepEqual(
    result.map((item) => [item.index, item.name, item.status, item.matches.map(({ id }) => id)]),
    [
      [1, "blob-report-1", "available", ["101"]],
      [2, "blob-report-2", "available", ["102"]],
      [3, "blob-report-3", "missing", []],
      [4, "blob-report-4", "available", ["104"]],
    ],
  );
});

test("the public replay preserves the run and both artifact IDs", () => {
  const { runId, attempt, artifacts, expected } = snapshots.pages;
  assert.equal(runId, "46263619891");
  assert.equal(attempt, 2);
  assert.deepEqual(diagnose(artifacts, expected).matches.map((item) => item.id), ["15311197664", "15310363990"]);
});

test("partial names do not match exact artifact names", () => {
  assert.equal(diagnose(snapshots.pages.artifacts, "github").status, "missing");
});
